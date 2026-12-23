package mailclient

import (
	"fmt"
	"mime"
	"net/smtp"
)

type Client struct {
	Addr string
}

func (client Client) Send(email string, id int64) error {
	const from = "remath@example.com"

	subject := mime.QEncoding.Encode(
		"UTF-8",
		"ReMath — пора повторить тему",
	)

	message := "From: ReMath <" + from + ">\r\n" +
		"To: " + email + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: 8bit\r\n\r\n" +
		fmt.Sprintf("Пора повторить тему в ReMath!\r\nНапоминание №%d.\r\n", id)

	return smtp.SendMail(
		client.Addr,
		nil,
		from,
		[]string{email},
		[]byte(message),
	)
}