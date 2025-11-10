package models

import "net/mail"

func IsValidEmailSimple(email string) bool {
    _, err := mail.ParseAddress(email)
    return err == nil
}