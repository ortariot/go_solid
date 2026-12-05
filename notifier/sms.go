package notifier

import "fmt"

type SMSSender struct{}

var _ Notifier = (*SMSSender)(nil)

func NewSMSSender() *SMSSender {
	return &SMSSender{}
}

func (s *SMSSender) Send(customer string) error {
	fmt.Printf("[SMS] SMS-сообщение отправлено клиенту %s\n", customer)
	return nil
}
