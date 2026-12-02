package recipient

import "testing"

func TestBillingAddressFallsBackToTheContactEmail(t *testing.T) {
	blank := "  "
	billing := "ap@client.example"
	for _, tt := range []struct {
		name    string
		billing *string
		want    string
	}{
		{"unset", nil, "contact@client.example"},
		{"blank", &blank, "contact@client.example"},
		{"set", &billing, "ap@client.example"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := RecipientJson{Email: "contact@client.example", BillingEmail: tt.billing}
			if got := r.BillingAddress(); got != tt.want {
				t.Errorf("BillingAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}
