package actions

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
	"autobudget/simplefin"
)

// SyncEvery is how often bank sync runs on its own. The Bridge expects at most 24 reads a day.
const SyncEvery = 6 * time.Hour

// syncOverlap re-reads a few days before the last sync, because banks post late.
const syncOverlap = 5 * 24 * time.Hour

// minManualSync keeps "Sync now" from spending the Bridge's daily allowance.
const minManualSync = 10 * time.Minute

// BankConnection is a connection with the accounts this person may see. Mine is false for someone
// else's connection in the household, which shows only the accounts they shared.
type BankConnection struct {
	models.BankConnection
	Mine        bool                 `json:"mine"`
	ConnectedBy string               `json:"connected_by"`
	Accounts    []models.BankAccount `json:"accounts"`
}

// BankConnections lists this person's own bank connections with all their accounts, then other
// household members' connections with only the accounts they shared.
func BankConnections(ctx context.Context, user *models.User) ([]BankConnection, error) {
	connections, err := model.Query[models.BankConnection]().WhereEq("household_id", user.HouseholdID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	mine, others := []BankConnection{}, []BankConnection{}
	for _, connection := range connections {
		own := connection.UserID == user.ID
		query := model.Query[models.BankAccount]().WhereEq("bank_connection_id", connection.ID)
		if !own {
			query = query.WhereEq("shared", true)
		}
		accounts, err := query.OrderBy("bank").OrderBy("name").OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		if own {
			mine = append(mine, BankConnection{BankConnection: connection, Mine: true, ConnectedBy: user.Name, Accounts: accounts})
			continue
		}
		if len(accounts) == 0 {
			continue
		}
		owner, err := model.Find[models.User](ctx, connection.UserID)
		if err != nil {
			return nil, err
		}
		others = append(others, BankConnection{BankConnection: connection, ConnectedBy: owner.Name, Accounts: accounts})
	}

	return append(mine, others...), nil
}

// ConnectBank claims a SimpleFIN setup token for this person and reads their accounts.
func ConnectBank(ctx context.Context, user *models.User, token string) (models.BankConnection, error) {
	access, err := simplefin.Claim(ctx, token)
	switch {
	case errors.Is(err, simplefin.ErrBadToken):
		return models.BankConnection{}, &Problem{"token", "That doesn't look like a SimpleFIN setup token. Copy the whole token from SimpleFIN and paste it here."}
	case errors.Is(err, simplefin.ErrClaimed):
		return models.BankConnection{}, &Problem{"token", "That setup token was already used. If you didn't use it, turn it off in SimpleFIN, then make a new one."}
	case err != nil:
		return models.BankConnection{}, &Problem{"token", "Couldn't reach SimpleFIN to claim the token. Try again in a minute."}
	}

	connection := models.BankConnection{HouseholdID: user.HouseholdID, UserID: user.ID, AccessURL: new(crypt.NewEncrypted(access))}
	if err := model.Create(ctx, &connection); err != nil {
		return connection, err
	}

	return connection, SyncBank(ctx, &connection)
}

// FindBankConnection finds one of this person's own connections, which only they can disconnect.
func FindBankConnection(ctx context.Context, user *models.User, id int64) (models.BankConnection, error) {
	connection, err := model.Query[models.BankConnection]().WhereEq("user_id", user.ID).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return connection, ErrNotFound
	}

	return connection, err
}

// FindSyncableBankConnection finds a connection this person may sync now: their own, or one with
// an account shared with them.
func FindSyncableBankConnection(ctx context.Context, user *models.User, id int64) (models.BankConnection, error) {
	connection, err := model.Query[models.BankConnection]().WhereEq("household_id", user.HouseholdID).WhereEq("id", id).
		WhereGroup(func(q *model.Builder[models.BankConnection]) *model.Builder[models.BankConnection] {
			return q.WhereEq("user_id", user.ID).OrWhereGroup(func(q *model.Builder[models.BankConnection]) *model.Builder[models.BankConnection] {
				return q.WhereIn("id", model.Query[models.BankAccount]().WhereEq("shared", true).Select("bank_connection_id"))
			})
		}).
		First(ctx)
	if db.IsNotFound(err) {
		return connection, ErrNotFound
	}

	return connection, err
}

// DisconnectBank forgets a connection, its accounts, and their transactions. Check-ins it
// recorded stay in the budget's history.
func DisconnectBank(ctx context.Context, connection models.BankConnection) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		accounts := model.Query[models.BankAccount]().WhereEq("bank_connection_id", connection.ID).Select("id")
		if _, err := db.Table("check_ins").WhereIn("bank_account_id", accounts).Update(ctx, db.Values{"bank_account_id": nil}); err != nil {
			return err
		}
		if _, err := db.Table("bank_transactions").WhereIn("bank_account_id", accounts).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("bank_accounts").WhereEq("bank_connection_id", connection.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("bank_connections").WhereEq("id", connection.ID).Delete(ctx); err != nil {
			return err
		}
		live.HouseholdWide(ctx, connection.HouseholdID, "")

		return nil
	})
}

// SyncBankNow syncs a connection the person asked for, unless it synced moments ago.
func SyncBankNow(ctx context.Context, connection *models.BankConnection) error {
	if connection.SyncedAt != nil && date.Now(ctx).Sub(*connection.SyncedAt) < minManualSync {
		return &Problem{"connection", "It synced a few minutes ago. SimpleFIN allows only a few reads a day, so try again later."}
	}

	return SyncBank(ctx, connection)
}

// SyncAllBanks syncs every connection that hasn't synced in SyncEvery. A connection that fails
// keeps its error for its owner to see, and the rest still sync.
func SyncAllBanks(ctx context.Context) (int, error) {
	due := date.Now(ctx).Add(-SyncEvery + 10*time.Minute)
	connections, err := model.Query[models.BankConnection]().
		WhereGroup(func(q *model.Builder[models.BankConnection]) *model.Builder[models.BankConnection] {
			return q.WhereNull("synced_at").OrWhere("synced_at", "<", due)
		}).
		OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}

	synced := 0
	for _, connection := range connections {
		if err := SyncBank(ctx, &connection); err != nil {
			return synced, err
		}
		synced++
	}

	return synced, nil
}

// SyncBank reads a connection's accounts and recent transactions, then checks in each linked
// budget. SimpleFIN's own problems, such as a bank that needs signing in again, are saved on the
// connection for the person to see rather than returned.
func SyncBank(ctx context.Context, connection *models.BankConnection) error {
	household, err := model.Find[models.Household](ctx, connection.HouseholdID)
	if err != nil {
		return err
	}
	loc := (Budget{Household: household}).Location()
	now := date.Now(ctx)
	earliest := simplefin.Earliest(now)
	since := earliest
	if connection.SyncedAt != nil && connection.SyncedAt.Add(-syncOverlap).After(since) {
		since = connection.SyncedAt.Add(-syncOverlap)
	}

	accounts, messages, err := simplefin.Accounts(ctx, connection.AccessURL.Value, since)
	if err != nil {
		problem := "Couldn't reach SimpleFIN. It will try again at the next sync."
		if errors.Is(err, simplefin.ErrRefused) {
			problem = "SimpleFIN refused access. The connection may have been turned off there, or the subscription needs renewing. Disconnect and connect again with a new setup token."
		}
		return saveSyncResult(ctx, connection, nil, &problem)
	}
	if since.After(earliest) {
		accounts, err = withHistoryForNewAccounts(ctx, connection, accounts, earliest)
		if err != nil {
			return err
		}
	}

	for _, remote := range accounts {
		account, err := saveBankAccount(ctx, connection.ID, remote, loc)
		if err != nil {
			return err
		}
		if account.BudgetID != nil {
			if err := checkInFromBank(ctx, account); err != nil {
				return err
			}
		}
	}

	if err := learnPayFromBank(ctx, connection); err != nil {
		return err
	}

	var problem *string
	if len(messages) > 0 {
		joined := strings.Join(messages, " ")
		problem = &joined
	}

	return saveSyncResult(ctx, connection, &now, problem)
}

// withHistoryForNewAccounts reads the full history of accounts this connection hasn't seen
// before, such as one added at SimpleFIN after connecting, since a routine sync only reaches back a
// few days. If that read fails, the account keeps the few days it has and fills in over time.
func withHistoryForNewAccounts(ctx context.Context, connection *models.BankConnection, accounts []simplefin.Account, earliest time.Time) ([]simplefin.Account, error) {
	ids := []string{}
	for _, remote := range accounts {
		ids = append(ids, remote.ID)
	}
	known, err := db.Table("bank_accounts").WhereEq("bank_connection_id", connection.ID).WhereIn("remote_id", ids).Pluck[string](ctx, "remote_id")
	if err != nil {
		return accounts, err
	}
	fresh := []string{}
	for _, id := range ids {
		if !slices.Contains(known, id) {
			fresh = append(fresh, id)
		}
	}
	if len(fresh) == 0 {
		return accounts, nil
	}

	history, _, err := simplefin.Accounts(ctx, connection.AccessURL.Value, earliest, fresh...)
	if err != nil {
		return accounts, nil
	}
	for i, remote := range accounts {
		for _, full := range history {
			if full.ID == remote.ID {
				accounts[i].Transactions = full.Transactions
			}
		}
	}

	return accounts, nil
}

func saveSyncResult(ctx context.Context, connection *models.BankConnection, syncedAt *time.Time, problem *string) error {
	values := db.Values{"last_error": problem, "updated_at": date.Now(ctx)}
	connection.LastError = problem
	if syncedAt != nil {
		values["synced_at"] = *syncedAt
		connection.SyncedAt = syncedAt
	}
	_, err := db.Table("bank_connections").WhereEq("id", connection.ID).Update(ctx, values)

	return err
}

func saveBankAccount(ctx context.Context, connectionID int64, remote simplefin.Account, loc *time.Location) (models.BankAccount, error) {
	account, err := model.Query[models.BankAccount]().WhereEq("bank_connection_id", connectionID).WhereEq("remote_id", remote.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return account, err
	}
	account.BankConnectionID, account.RemoteID = connectionID, remote.ID
	account.Name, account.Bank, account.Currency = remote.Name, remote.Bank, remote.Currency
	account.Balance, account.Available, account.BalanceAt = remote.Balance, remote.Available, remote.BalanceAt
	if err := saveModel(ctx, &account, account.ID); err != nil {
		return account, err
	}

	existing, err := model.Query[models.BankTransaction]().WhereEq("bank_account_id", account.ID).WhereIn("remote_id", remoteIDs(remote.Transactions)).Get(ctx)
	if err != nil {
		return account, err
	}
	byRemote := map[string]models.BankTransaction{}
	for _, transaction := range existing {
		byRemote[transaction.RemoteID] = transaction
	}
	// A pending charge often comes back under a new ID once it posts, so pending ones are read
	// fresh each time.
	if _, err := db.Table("bank_transactions").WhereEq("bank_account_id", account.ID).WhereEq("pending", true).WhereNotIn("remote_id", remoteIDs(remote.Transactions)).Delete(ctx); err != nil {
		return account, err
	}

	for _, t := range remote.Transactions {
		transaction := byRemote[t.ID]
		transaction.BankAccountID, transaction.RemoteID = account.ID, t.ID
		transaction.Amount, transaction.Description, transaction.Pending = t.Amount, t.Description, t.Pending
		transaction.PostedOn = nil
		if !t.Posted.IsZero() {
			posted := date.Of(t.Posted.In(loc))
			transaction.PostedOn = &posted
		}
		if err := saveModel(ctx, &transaction, transaction.ID); err != nil {
			return account, err
		}
	}

	return account, nil
}

func remoteIDs(transactions []simplefin.Transaction) []string {
	ids := []string{""}
	for _, t := range transactions {
		ids = append(ids, t.ID)
	}

	return ids
}

// checkInFromBank records a linked budget's balance at the end of the day before the bank's
// balance date: the balance less what posted that day. Check-ins mean the end of a day, after that
// day's payday, so a balance read at noon would otherwise miss a deposit still to come. A check-in
// a person entered for that day or later wins.
func checkInFromBank(ctx context.Context, account models.BankAccount) error {
	budgetModel, err := model.Query[models.Budget]().WhereEq("id", *account.BudgetID).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	b, err := LoadBudget(ctx, budgetModel)
	if err != nil {
		return err
	}

	day := date.Of(account.BalanceAt.In(b.Location()))
	on := day.AddDays(-1)
	if today := b.Today(ctx); on.After(today) {
		on = today
	}
	var postedThatDay int64
	transactions, err := model.Query[models.BankTransaction]().WhereEq("bank_account_id", account.ID).WhereEq("pending", false).WhereEq("posted_on", day).Get(ctx)
	if err != nil {
		return err
	}
	for _, t := range transactions {
		postedThatDay += t.Amount
	}

	byPerson, err := db.Table("check_ins").WhereEq("budget_id", budgetModel.ID).WhereNull("bank_account_id").Where("on_date", ">=", on).Count(ctx)
	if err != nil || byPerson > 0 {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("check_ins").WhereEq("budget_id", budgetModel.ID).WhereNotNull("bank_account_id").Where("on_date", ">=", on).Delete(ctx); err != nil {
			return err
		}
		b, err := LoadBudget(ctx, budgetModel)
		if err != nil {
			return err
		}
		note := "From bank sync: " + strings.TrimSpace(account.Bank+" "+account.Name)
		_, _, err = recordCheckIn(ctx, b, nil, &account.ID, account.Balance-postedThatDay, on, &note)

		return err
	})
}

// FindBankAccount finds a bank account this person may see: one of their own, or one someone else
// in the household shared.
func FindBankAccount(ctx context.Context, user *models.User, id int64) (models.BankAccount, error) {
	account, err := model.Query[models.BankAccount]().WhereEq("id", id).
		WhereIn("bank_connection_id", model.Query[models.BankConnection]().WhereEq("household_id", user.HouseholdID).Select("id")).
		WhereGroup(func(q *model.Builder[models.BankAccount]) *model.Builder[models.BankAccount] {
			return q.WhereEq("shared", true).OrWhereGroup(func(q *model.Builder[models.BankAccount]) *model.Builder[models.BankAccount] {
				return q.WhereIn("bank_connection_id", model.Query[models.BankConnection]().WhereEq("user_id", user.ID).Select("id"))
			})
		}).
		First(ctx)
	if db.IsNotFound(err) {
		return account, ErrNotFound
	}

	return account, err
}

// ShareBankAccount shows an account to everyone in the household, or only to the person who
// connected it again. Only that person can change it. A budget someone else linked it to keeps
// checking in from it.
func ShareBankAccount(ctx context.Context, user *models.User, account models.BankAccount, shared bool) (models.BankAccount, error) {
	if _, err := FindBankConnection(ctx, user, account.BankConnectionID); err != nil {
		return account, &Problem{"shared", "Only the person who connected this bank can change who sees its accounts."}
	}
	account.Shared = shared
	_, err := db.Table("bank_accounts").WhereEq("id", account.ID).Update(ctx, db.Values{"shared": shared, "updated_at": date.Now(ctx)})
	if err == nil && shared {
		live.HouseholdWide(ctx, user.HouseholdID, "shared the "+account.Name+" account")
	} else if err == nil {
		live.HouseholdWide(ctx, user.HouseholdID, "")
	}

	return account, err
}

// LinkBankAccount makes a bank account check in a budget the person can see after each sync, or
// stops it with nil. A budget follows one bank account, so linking takes the budget from any
// other account, and the budget checks in right away from the last sync.
func LinkBankAccount(ctx context.Context, user *models.User, account models.BankAccount, budgetID *int64) (models.BankAccount, error) {
	if budgetID != nil {
		if _, err := FindBudget(ctx, user, *budgetID); err != nil {
			return account, &Problem{"budget_id", "Pick one of your budgets."}
		}
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if budgetID != nil {
			if _, err := db.Table("bank_accounts").WhereEq("budget_id", *budgetID).WhereNe("id", account.ID).Update(ctx, db.Values{"budget_id": nil, "updated_at": date.Now(ctx)}); err != nil {
				return err
			}
		}
		account.BudgetID = budgetID
		_, err := db.Table("bank_accounts").WhereEq("id", account.ID).Update(ctx, db.Values{"budget_id": budgetID, "updated_at": date.Now(ctx)})

		return err
	})
	if err != nil {
		return account, err
	}
	live.HouseholdWide(ctx, user.HouseholdID, "")
	if budgetID == nil {
		return account, nil
	}

	return account, checkInFromBank(ctx, account)
}

// BankTransaction is a transaction with the account it's in.
type BankTransaction struct {
	models.BankTransaction
	Account string `json:"account"`
}

// TransactionFilter narrows BankTransactions. Days counts back from today, and Search matches the
// description.
type TransactionFilter struct {
	AccountID *int64
	Days      int
	Search    string
	Limit     int
}

// BankTransactions lists recent transactions in the bank accounts this person may see, newest first, pending ones
// on top.
func BankTransactions(ctx context.Context, user *models.User, f TransactionFilter) ([]BankTransaction, error) {
	connections, err := BankConnections(ctx, user)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	ids := []int64{}
	for _, connection := range connections {
		for _, account := range connection.Accounts {
			if f.AccountID == nil || *f.AccountID == account.ID {
				names[account.ID] = strings.TrimSpace(account.Bank + " " + account.Name)
				ids = append(ids, account.ID)
			}
		}
	}
	if f.AccountID != nil && len(ids) == 0 {
		return nil, ErrNotFound
	}
	if len(ids) == 0 {
		return []BankTransaction{}, nil
	}
	if f.Days <= 0 {
		f.Days = 30
	}
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}

	household, err := model.Find[models.Household](ctx, user.HouseholdID)
	if err != nil {
		return nil, err
	}
	from := date.TodayIn(ctx, (Budget{Household: household}).Location()).AddDays(-f.Days)
	query := model.Query[models.BankTransaction]().WhereIn("bank_account_id", ids).
		WhereGroup(func(q *model.Builder[models.BankTransaction]) *model.Builder[models.BankTransaction] {
			return q.WhereNull("posted_on").OrWhere("posted_on", ">=", from)
		})
	if search := strings.TrimSpace(f.Search); search != "" {
		query = query.WhereLike("description", "%"+search+"%", false)
	}
	rows, err := query.OrderByDesc("pending").OrderByDesc("posted_on").OrderByDesc("id").Limit(f.Limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	result := []BankTransaction{}
	for _, row := range rows {
		result = append(result, BankTransaction{BankTransaction: row, Account: names[row.BankAccountID]})
	}

	return result, nil
}

// saveModel creates a row that's new and saves one that isn't.
func saveModel[T any](ctx context.Context, row *T, id int64) error {
	if id == 0 {
		return model.Create(ctx, row)
	}

	return model.Save(ctx, row)
}
