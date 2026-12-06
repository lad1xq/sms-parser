package domain

import "testing"

func TestParser(t *testing.T) {
	cases := []struct {
		name, text, card, phone, kind, status string
	}{
		{"block", "заблокируйте карту 1111222233334444", "1111222233334444", "", Block, Parsed},
		{"unblock", "РАЗБЛОКИРУЙТЕ 1111222233334444 телефон +79990001122", "1111222233334444", "+79990001122", Unblock, Parsed},
		{"short", "заблокируйте 4444", "", "", Block, NeedsOperator},
		{"fifteen digits", "заблокируйте 111122223333444", "", "", Block, NeedsOperator},
		{"long", "заблокируйте 11112222333344445", "", "", Block, NeedsOperator},
		{"two cards", "заблокируйте 1111222233334444 и 2222333344445555", "", "", Block, NeedsOperator},
		{"unknown", "карта 1111222233334444, помогите", "1111222233334444", "", Unknown, NeedsOperator},
		{"phone without plus", "заблокируйте 1111222233334444 телефон 79990001122", "1111222233334444", "79990001122", Block, Parsed},
		{"two phones", "заблокируйте 1111222233334444 79990001122 79990002233", "1111222233334444", "", Block, NeedsOperator},
		{"repeated card", "заблокируйте 1111222233334444, карта 1111222233334444", "1111222233334444", "", Block, Parsed},
		{"conflicting", "заблокируйте или разблокируйте 1111222233334444", "1111222233334444", "", Unknown, NeedsOperator},
	}
	p := NewParser()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := p.Extract(c.text)
			if (r.Status == Parsed && r.Reason != nil) || (r.Status != Parsed && r.Reason == nil) {
				t.Fatal("incorrect reason")
			}
			value := func(p *string) string {
				if p == nil {
					return ""
				}
				return *p
			}
			if value(r.Card) != c.card || value(r.Phone) != c.phone || r.Type != c.kind || r.Status != c.status {
				t.Fatalf("unexpected result: %+v", r)
			}
		})
	}
}
