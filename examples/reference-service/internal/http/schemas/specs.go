package schemas

import (
	"errors"
	"strings"

	"github.com/michaelolof/gofi"

	"example.com/projectsvc/internal/domain"
)

// ProjectID identifies a project. A malformed ID never reaches a handler.
type ProjectID string

// ProjectIDSpec reads and writes a ProjectID as text. server.New registers it
// before the routes that use it.
var ProjectIDSpec = gofi.DefineCustomSpec(gofi.SpecDefinition[ProjectID, string]{
	SpecID: "project-id",
	Encode: func(id ProjectID) (string, error) { return string(id), nil },
	Decode: func(text string) (ProjectID, error) {
		if !strings.HasPrefix(text, "prj_") {
			return "", errors.New("project ID must start with prj_")
		}
		return ProjectID(text), nil
	},
})

// MoneyJSON is what clients send and receive for a domain.Money.
type MoneyJSON struct {
	Amount   int64  `json:"amount" validate:"required,min=1" description:"Minor units, such as cents." example:"150000"`
	Currency string `json:"currency" validate:"required,oneof=NGN USD"`
}

// MoneySpec reads and writes a domain.Money as an object.
var MoneySpec = gofi.DefineCustomSpec(gofi.SpecDefinition[domain.Money, MoneyJSON]{
	SpecID: "money",
	Encode: func(m domain.Money) (MoneyJSON, error) {
		return MoneyJSON{Amount: m.Minor, Currency: m.Currency}, nil
	},
	Decode: func(in MoneyJSON) (domain.Money, error) {
		return domain.Money{Minor: in.Amount, Currency: in.Currency}, nil
	},
})
