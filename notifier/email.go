package notifier

import "fmt"

type EmailSender struct{}

var _ Notifier = (*EmailSender)(nil)

func NewEmailSender() *EmailSender {
	return &EmailSender{}
}

func (s *EmailSender) Send(customer string) error {
	fmt.Printf("[Email] Уведомление отправлено клиенту %s\n", customer)
	return nil
}
