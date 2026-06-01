package domain

import "testing"

func TestAgeLabelsAndGroups(t *testing.T) {
	if got := AgeLabel("00"); got != "0-11 months" {
		t.Fatalf("AgeLabel(00) = %q", got)
	}
	age10, _ := AgeByCode("10")
	age60, _ := AgeByCode("60")
	age65, _ := AgeByCode("65")
	if !IsChild(age10) {
		t.Fatal("10-14 should be grouped as children")
	}
	if !IsWorkingAge(age60) {
		t.Fatal("60-64 should be grouped as working age")
	}
	if !IsOlderAdult(age65) {
		t.Fatal("65-69 should be grouped as older adults")
	}
}
