// Package simplefin reads bank balances and transactions through SimpleFIN (https://www.simplefin.org),
// usually the SimpleFIN Bridge. A person makes a setup token there; claiming it once gives an
// access URL with credentials in it, which is all a later read needs.
package simplefin

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/numeric"

	"autobudget/netguard"
)

// MaxDays is the longest span one request may cover on the Bridge. A request for more comes back
// capped, with a warning in errlist.
const MaxDays = 90

// Earliest is the furthest back a request starting now may reach. It stays two days inside
// MaxDays because the Bridge counts whole days, so exactly 90 days back already reads as more.
func Earliest(now time.Time) time.Time {
	return now.AddDate(0, 0, -(MaxDays - 2))
}

var (
	// ErrBadToken means the text pasted isn't a setup token.
	ErrBadToken = errors.New("simplefin: that isn't a SimpleFIN setup token")
	// ErrClaimed means the setup token was already used, or never existed. Someone else may have
	// used it, so the person should turn it off at their SimpleFIN account.
	ErrClaimed = errors.New("simplefin: that setup token was already used")
	// ErrRefused means SimpleFIN turned the access URL down: access was revoked, or the account
	// needs payment.
	ErrRefused = errors.New("simplefin: SimpleFIN refused access")
)

// Claim exchanges a setup token for an access URL. A setup token works once.
func Claim(ctx context.Context, token string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(strings.TrimSpace(token))
	}
	if err != nil {
		return "", ErrBadToken
	}
	claim, err := url.Parse(strings.TrimSpace(string(decoded)))
	if err != nil || claim.Scheme != "https" || claim.Host == "" {
		return "", ErrBadToken
	}

	res, err := client().RedactURL().Post(ctx, claim.String())
	if err != nil {
		return "", fmt.Errorf("simplefin: couldn't reach SimpleFIN: %w", err)
	}
	if res.Status == 403 {
		return "", ErrClaimed
	}
	if !res.Successful() {
		return "", fmt.Errorf("simplefin: claiming the token failed with status %d", res.Status)
	}

	access := strings.TrimSpace(res.Text())
	if _, _, _, err := split(access); err != nil {
		return "", err
	}

	return access, nil
}

// Account is one bank account and the transactions asked for.
type Account struct {
	ID       string
	Name     string
	Bank     string
	Currency string
	// Balance and Available are in cents. Available is nil when the bank doesn't say.
	Balance      int64
	Available    *int64
	BalanceAt    time.Time
	Transactions []Transaction
}

type Transaction struct {
	ID          string
	Amount      int64
	Description string
	// Posted is when it cleared, or zero while it's pending.
	Posted  time.Time
	Pending bool
}

// Accounts reads every account with its transactions from since until now, pending ones
// included, or only the accounts named. Messages are SimpleFIN's own words to show the person,
// such as a bank that needs signing in again.
func Accounts(ctx context.Context, access string, since time.Time, only ...string) ([]Account, []string, error) {
	base, user, password, err := split(access)
	if err != nil {
		return nil, nil, err
	}

	query := url.Values{"start-date": {strconv.FormatInt(since.Unix(), 10)}, "pending": {"1"}}
	if len(only) > 0 {
		query["account"] = only
	}
	res, err := client().RedactURL().BasicAuth(user, password).Query(query).Get(ctx, base+"/accounts")
	if err != nil {
		return nil, nil, fmt.Errorf("simplefin: couldn't reach SimpleFIN: %w", err)
	}
	if res.Status == 402 || res.Status == 403 {
		return nil, nil, ErrRefused
	}
	if !res.Successful() {
		return nil, nil, fmt.Errorf("simplefin: reading accounts failed with status %d", res.Status)
	}

	set, err := res.JSON[accountSet]()
	if err != nil {
		return nil, nil, fmt.Errorf("simplefin: SimpleFIN's answer didn't make sense: %w", err)
	}

	return set.accounts()
}

type accountSet struct {
	Errors  []string `json:"errors"`
	Errlist []struct {
		Message string `json:"msg"`
	} `json:"errlist"`
	Connections []struct {
		ID   string `json:"conn_id"`
		Name string `json:"name"`
	} `json:"connections"`
	Accounts []struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		ConnID    string  `json:"conn_id"`
		Currency  string  `json:"currency"`
		Balance   string  `json:"balance"`
		Available *string `json:"available-balance"`
		BalanceAt int64   `json:"balance-date"`
		Org       *struct {
			Name string `json:"name"`
		} `json:"org"`
		Transactions []struct {
			ID          string `json:"id"`
			Posted      int64  `json:"posted"`
			Amount      string `json:"amount"`
			Description string `json:"description"`
			Pending     bool   `json:"pending"`
		} `json:"transactions"`
	} `json:"accounts"`
}

func (s accountSet) accounts() ([]Account, []string, error) {
	messages := []string{}
	for _, e := range s.Errlist {
		messages = append(messages, e.Message)
	}
	if len(messages) == 0 {
		messages = append(messages, s.Errors...)
	}
	banks := map[string]string{}
	for _, connection := range s.Connections {
		banks[connection.ID] = connection.Name
	}

	accounts := []Account{}
	for _, raw := range s.Accounts {
		balance, err := Cents(raw.Balance)
		if err != nil {
			return nil, nil, err
		}
		account := Account{ID: raw.ID, Name: raw.Name, Bank: banks[raw.ConnID], Currency: raw.Currency, Balance: balance, BalanceAt: time.Unix(raw.BalanceAt, 0).UTC()}
		if account.Bank == "" && raw.Org != nil {
			account.Bank = raw.Org.Name
		}
		if raw.Available != nil {
			if available, err := Cents(*raw.Available); err == nil {
				account.Available = &available
			}
		}
		for _, t := range raw.Transactions {
			amount, err := Cents(t.Amount)
			if err != nil {
				return nil, nil, err
			}
			transaction := Transaction{ID: t.ID, Amount: amount, Description: t.Description, Pending: t.Pending || t.Posted == 0}
			if t.Posted != 0 {
				transaction.Posted = time.Unix(t.Posted, 0).UTC()
			}
			account.Transactions = append(account.Transactions, transaction)
		}
		accounts = append(accounts, account)
	}

	return accounts, messages, nil
}

// Cents turns SimpleFIN's decimal strings, such as "-12.30", into cents.
func Cents(amount string) (int64, error) {
	d, err := numeric.Parse(strings.TrimSpace(amount))
	if err != nil {
		return 0, fmt.Errorf("simplefin: %q isn't an amount", amount)
	}

	return strconv.ParseInt(d.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)
}

// split takes the credentials out of an access URL, so they go in a header instead.
func split(access string) (base, user, password string, err error) {
	u, err := url.Parse(access)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User == nil {
		return "", "", "", errors.New("simplefin: SimpleFIN sent back an access URL that doesn't work")
	}
	user = u.User.Username()
	password, _ = u.User.Password()
	u.User = nil

	return strings.TrimSuffix(u.String(), "/"), user, password, nil
}

func client() *httpclient.Client {
	return httpclient.Timeout(30 * time.Second).Transport(netguard.Shared())
}
