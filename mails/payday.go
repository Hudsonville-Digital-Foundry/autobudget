// Package mails holds the emails Autobudget sends.
package mails

import (
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/mail"
)

// Payday is the morning-of-payday email, sent only when a payday needs a hand.
type Payday struct {
	Name    string
	On      date.Date
	Budgets []PaydayBudget
}

type PaydayBudget struct {
	Name      string
	Status    string
	ShortBy   int64
	AheadBy   int64
	NeededNow int64
	Transfers []PaydayTransfer
	Cards     []PaydayCard
	Splits    []PaydaySplit
}

// PaydayTransfer is one paycheck's transfer today. Deposit is its direct-deposit split, and
// ByHand what to transfer on top of it.
type PaydayTransfer struct {
	Name    string
	Amount  int64
	Deposit int64
	ByHand  int64
}

type PaydayCard struct {
	Name    string
	Payment int64
	On      date.Date
}

type PaydaySplit struct {
	Name   string
	Split  int64
	Steady int64
}

func (m Payday) Build() mail.Message {
	subject := "Payday: something needs a hand"
	if len(m.Budgets) == 1 && len(m.Budgets[0].Transfers) == 1 && m.Budgets[0].Transfers[0].ByHand > 0 {
		subject = "Payday: transfer " + Money(m.Budgets[0].Transfers[0].ByHand) + " to " + m.Budgets[0].Name
	}

	return mail.Message{Subject: subject, View: "mails.payday", Data: m}
}

// Day is the date as people say it, such as Friday, December 11.
func (m Payday) Day() string { return m.On.Format("Monday, January 2") }

// NeedsAction is whether the payday asks anything of a person. When every paycheck's split covers
// its transfer, nothing is short, and no split needs changing, it doesn't.
func (b PaydayBudget) NeedsAction() bool {
	if b.NeededNow > 0 || len(b.Splits) > 0 {
		return true
	}
	for _, transfer := range b.Transfers {
		if transfer.ByHand > 0 {
			return true
		}
	}

	return false
}

// StatusText says how the budget stands in a few words.
func (b PaydayBudget) StatusText() string {
	switch b.Status {
	case "short":
		return "Catching up, " + Money(b.ShortBy) + " to go."
	case "ahead":
		return "Ahead by " + Money(b.AheadBy) + "."
	default:
		return "On track."
	}
}

func (t PaydayTransfer) Line(budget string) string {
	switch {
	case t.Deposit > 0 && t.ByHand == 0:
		return t.Name + ": " + Money(t.Deposit) + " arrives by direct deposit. Nothing to transfer."
	case t.Deposit > 0:
		return t.Name + ": " + Money(t.Deposit) + " arrives by direct deposit. Transfer " + Money(t.ByHand) + " more to " + budget + "."
	default:
		return t.Name + ": transfer " + Money(t.Amount) + " to " + budget + "."
	}
}

func (c PaydayCard) Line() string {
	return c.Name + " autopays " + Money(c.Payment) + " on " + c.On.Format("January 2") + "."
}

func (s PaydaySplit) Line() string {
	verb := "Raise"
	if s.Split > s.Steady {
		verb = "Lower"
	}

	return verb + " " + s.Name + "'s direct-deposit split from " + Money(s.Split) + " to " + Money(s.Steady) + "."
}

// Money formats cents as dollars, such as $1,234.56.
func Money(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := strconv.FormatInt(cents/100, 10)
	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}

	return sign + "$" + grouped.String() + "." + strconv.FormatInt(cents%100+100, 10)[1:]
}

// NeededNowLine asks for money that has to go in before the next payday, or is empty.
func (b PaydayBudget) NeededNowLine() string {
	if b.NeededNow <= 0 {
		return ""
	}

	return "A bill comes due before the next payday, so transfer " + Money(b.NeededNow) + " now if you can."
}
