package recipient

import "strings"

func (r RecipientJson) BillingAddress() string {
	if r.BillingEmail != nil {
		if billing := strings.TrimSpace(*r.BillingEmail); billing != "" {
			return billing
		}
	}
	return r.Email
}
