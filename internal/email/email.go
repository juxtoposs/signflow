// Package email sends signing links.
package email

import (
	"fmt"
	"log"
	"net"
	"net/smtp"
)

type Sender interface {
	Send(to, subject, body string) error
}

// Log prints the message instead of sending it.
type Log struct{}

func (Log) Send(to, subject, body string) error {
	log.Printf("EMAIL to=%s subject=%q\n%s", to, subject, body)
	return nil
}

type SMTP struct{ Addr, User, Password, From string }

// Send expects a validated address and a fixed subject (no line breaks).
func (s SMTP) Send(to, subject, body string) error {
	host, _, err := net.SplitHostPort(s.Addr)
	if err != nil {
		return err
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", s.From, to, subject, body)
	return smtp.SendMail(s.Addr, smtp.PlainAuth("", s.User, s.Password, host), s.From, []string{to}, []byte(msg))
}
