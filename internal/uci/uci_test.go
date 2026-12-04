package uci

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	data := []byte(`
option orphan 'ignored'

config dnsmasq
	option domain 'lan.example.com'

# a comment
config dhcp 'lan'
	option interface "lan"

config host
	option name 'nas'
	list tag 'Aqara G100'
	list tag 'Camera'
	option bare value with spaces
`)

	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []Section{
		{Type: "dnsmasq", Options: map[string][]string{"domain": {"lan.example.com"}}},
		{Type: "dhcp", Name: "lan", Options: map[string][]string{"interface": {"lan"}}},
		{Type: "host", Options: map[string][]string{
			"name": {"nas"},
			"tag":  {"Aqara G100", "Camera"},
			"bare": {"value with spaces"},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() =\n%#v\nwant\n%#v", got, want)
	}

	if n := Count(got, "host"); n != 1 {
		t.Errorf("Count(host) = %d, want 1", n)
	}
	if v := got[2].Get("tag"); v != "Aqara G100" {
		t.Errorf("Get(tag) = %q, want first value", v)
	}
	if v := got[0].Get("missing"); v != "" {
		t.Errorf("Get(missing) = %q, want empty", v)
	}
}
