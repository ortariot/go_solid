package notifier

type Notifier interface {
	Send(customer string) error
}
