package eet

import (
	"errors"
	"strings"
	"testing"
)

func TestRegisterValidate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		change     func(Register) Register
		wantField  string
		wantReason string
	}{
		{name: "valid without delegation"},
		{name: "valid with delegation", change: func(r Register) Register { r.DelegatingEIC = "CZ683555118"; return r }},
		{name: "invalid taxpayer", change: func(r Register) Register { r.EIC = "123"; return r }, wantField: "eic_popl", wantReason: "does not match"},
		{name: "invalid delegating taxpayer", change: func(r Register) Register { r.DelegatingEIC = "CZ123"; return r }, wantField: "eic_poverujiciho", wantReason: "does not match"},
		{name: "invalid unit", change: func(r Register) Register { r.UnitID = 0; return r }, wantField: "id_jednotky", wantReason: "is outside"},
		{name: "invalid register", change: func(r Register) Register { r.RegisterID = "Pokladna č. 1"; return r }, wantField: "id_pokl", wantReason: "does not match"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			register := Register{EIC: testEIC, UnitID: MinUnitID, RegisterID: "POKLADNA 1"}
			if tc.change != nil {
				register = tc.change(register)
			}
			err := register.Validate()
			if tc.wantField == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			errs, ok := errors.AsType[ValidationErrors](err)
			if !ok || len(errs) != 1 || errs[0].Field != tc.wantField || !strings.Contains(errs[0].Reason, tc.wantReason) {
				t.Fatalf("Validate() = %v, want %s with reason containing %q", err, tc.wantField, tc.wantReason)
			}
		})
	}
}
