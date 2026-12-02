package eet

import (
	"fmt"
	"regexp"
)

const (
	MinUnitID = 1
	MaxUnitID = 999_999_999
)

var (
	eicPattern        = regexp.MustCompile(`^CZ[0-9]{8,10}$`)
	registerIDPattern = regexp.MustCompile(`^[0-9a-zA-Z\.,:;/#\-_ ]{1,20}$`)
)

type Register struct {
	EIC               string
	DelegatingEIC     string
	MultipleTaxpayers bool
	UnitID            int
	RegisterID        string
}

func (r Register) Validate() error {
	errs := r.validationErrors()
	if len(errs) == 0 {
		return nil
	}
	return errs
}

func (r Register) validationErrors() ValidationErrors {
	var errs ValidationErrors
	if !eicPattern.MatchString(r.EIC) {
		errs = append(errs, &ValidationError{Field: "eic_popl", Reason: fmt.Sprintf("%q does not match %s", r.EIC, eicPattern)})
	}
	if r.DelegatingEIC != "" && !eicPattern.MatchString(r.DelegatingEIC) {
		errs = append(errs, &ValidationError{Field: "eic_poverujiciho", Reason: fmt.Sprintf("%q does not match %s", r.DelegatingEIC, eicPattern)})
	}
	if r.UnitID < MinUnitID || r.UnitID > MaxUnitID {
		errs = append(errs, &ValidationError{Field: "id_jednotky", Reason: fmt.Sprintf("%d is outside %d..%d", r.UnitID, MinUnitID, MaxUnitID)})
	}
	if !registerIDPattern.MatchString(r.RegisterID) {
		errs = append(errs, &ValidationError{Field: "id_pokl", Reason: fmt.Sprintf("%q does not match %s", r.RegisterID, registerIDPattern)})
	}
	return errs
}
