package notifier

import (
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout перехватывает вывод в os.Stdout на время выполнения fn.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("close pipe error = %v", err)
	}
	os.Stdout = old

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe error = %v", err)
	}
	return string(out)
}

func TestEmailSender_Send(t *testing.T) {
	sender := NewEmailSender()

	out := captureStdout(t, func() {
		if err := sender.Send("Иван"); err != nil {
			t.Errorf("Send() error = %v, want nil", err)
		}
	})

	if !strings.Contains(out, "[Email] Уведомление отправлено клиенту Иван") {
		t.Errorf("output = %q, want email notification for Иван", out)
	}
}

func TestSMSSender_Send(t *testing.T) {
	sender := NewSMSSender()

	out := captureStdout(t, func() {
		if err := sender.Send("Мария"); err != nil {
			t.Errorf("Send() error = %v, want nil", err)
		}
	})

	if !strings.Contains(out, "[SMS] SMS-сообщение отправлено клиенту Мария") {
		t.Errorf("output = %q, want SMS notification for Мария", out)
	}
}
