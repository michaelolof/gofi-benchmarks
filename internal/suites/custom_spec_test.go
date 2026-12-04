package suites

import (
	"fmt"
	"strings"
	"testing"

	"github.com/michaelolof/gofi"
	"github.com/stretchr/testify/assert"
)

// =============================================================================
// Custom Spec Type for Testing
// =============================================================================

type currencySpec struct{}

func (currencySpec) SpecID() string { return "currency" }
func (currencySpec) Format() string { return "currency" }

func (currencySpec) Encode(cents int) (string, error) {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100), nil
}

func (currencySpec) Decode(s string) (int, error) {
	parts := strings.Split(strings.TrimPrefix(s, "$"), ".")
	if len(parts) != 2 {
		return 0, fmt.Errorf("currency decode: invalid format %q", s)
	}
	var dollars, cents int
	fmt.Sscanf(parts[0], "%d", &dollars)
	fmt.Sscanf(parts[1], "%d", &cents)
	return dollars*100 + cents, nil
}

// =============================================================================
// 1. Register and Use Custom Spec on Request
// =============================================================================

func TestCustomSpec_RequestDecode(t *testing.T) {
	type schema struct {
		Request struct {
			Query struct {
				Amount int `json:"amount" spec:"currency" validate:"required"`
			}
		}
	}

	handler := gofi.RouteOptions{
		Schema: &schema{},
		Handler: func(c gofi.Context) error {
			s, err := gofi.ValidateAndBind[schema](c)
			assert.Nil(t, err)
			assert.Equal(t, 1999, s.Request.Query.Amount, "Expected Amount=1999 (cents)")
			return c.SendString(200, "ok")
		},
	}

	m := gofi.NewRouter()
	m.RegisterSpec(gofi.UseSpec(currencySpec{}))

	rec, err := m.Inject(gofi.InjectOptions{
		Method: "GET",
		Path:   "/products",
		Query: map[string]string{
			"amount": "$19.99",
		},
		Handler: &handler,
	})
	assert.Nil(t, err)
	assert.Equal(t, 200, rec.StatusCode)
}

// =============================================================================
// 2. Custom Spec on Response Headers
// =============================================================================

func TestCustomSpec_ResponseEncode(t *testing.T) {
	type schema struct {
		Ok struct {
			Header struct {
				Price int `json:"X-Price" spec:"currency"`
			}
			Body string
		}
	}

	handler := gofi.RouteOptions{
		Schema: &schema{},
		Handler: func(c gofi.Context) error {
			s, err := gofi.ValidateAndBind[schema](c)
			assert.Nil(t, err)
			s.Ok.Header.Price = 4250
			s.Ok.Body = "priced"
			return c.Send(200, s.Ok)
		},
	}

	m := gofi.NewRouter()
	m.RegisterSpec(gofi.UseSpec(currencySpec{}))

	rec, err := m.Inject(gofi.InjectOptions{
		Method:  "GET",
		Path:    "/price",
		Handler: &handler,
	})
	assert.Nil(t, err)
	assert.Equal(t, "$42.50", rec.HeaderMap.Get("X-Price"))
}

// =============================================================================
// 3. DefineCustomSpec helper
// =============================================================================

func TestCustomSpec_DefineCustomSpec(t *testing.T) {
	spec := gofi.DefineCustomSpec(gofi.SpecDefinition[string, string]{
		SpecID: "uppercase",
		Format: "uppercase",
		Encode: func(s string) (string, error) { return strings.ToLower(s), nil },
		Decode: func(s string) (string, error) { return strings.ToUpper(s), nil },
	})
	assert.Equal(t, "uppercase", spec.SpecID())
	assert.Equal(t, "uppercase", spec.Format())

	type schema struct {
		Request struct {
			Body struct {
				V string `json:"v" spec:"uppercase"`
			}
		}
		Ok struct {
			Body struct {
				V string `json:"v" spec:"uppercase"`
			}
		}
	}
	m := gofi.NewRouter()
	m.RegisterSpec(spec)
	rec, err := m.Inject(gofi.InjectOptions{
		Method: "POST",
		Path:   "/v",
		Body:   strings.NewReader(`{"v":"hello"}`),
		Handler: &gofi.RouteOptions{Schema: &schema{}, Handler: func(c gofi.Context) error {
			s, err := gofi.ValidateAndBind[schema](c)
			if err != nil {
				return err
			}
			assert.Equal(t, "HELLO", s.Request.Body.V)
			s.Ok.Body.V = s.Request.Body.V
			return c.Send(200, s.Ok)
		}},
	})
	assert.Nil(t, err)
	assert.Equal(t, `{"v":"hello"}`, strings.TrimSpace(string(rec.Body)))
}

// =============================================================================
// 4. A spec whose JSON form is an object, and a list of spec values
// =============================================================================

type point struct{ lat, lng float64 }

type pointJSON struct {
	Lat float64 `json:"lat" validate:"min=-90,max=90"`
	Lng float64 `json:"lng" validate:"min=-180,max=180"`
}

var pointSpec = gofi.DefineCustomSpec(gofi.SpecDefinition[point, pointJSON]{
	SpecID: "point",
	Encode: func(p point) (pointJSON, error) { return pointJSON{p.lat, p.lng}, nil },
	Decode: func(in pointJSON) (point, error) { return point{in.Lat, in.Lng}, nil },
})

func TestCustomSpec_ObjectsAndLists(t *testing.T) {
	type schema struct {
		Request struct {
			Body struct {
				Home  point   `json:"home" spec:"point"`
				Stops []point `json:"stops" spec:"point"`
			}
		}
		Ok struct {
			Body struct {
				Home  point   `json:"home" spec:"point"`
				Stops []point `json:"stops" spec:"point"`
			}
		}
	}
	m := gofi.NewRouter()
	m.RegisterSpec(pointSpec)
	m.Post("/trip", gofi.RouteOptions{Schema: &schema{}, Handler: func(c gofi.Context) error {
		s, err := gofi.ValidateAndBind[schema](c)
		if err != nil {
			return err
		}
		s.Ok.Body.Home, s.Ok.Body.Stops = s.Request.Body.Home, s.Request.Body.Stops
		return c.Send(200, s.Ok)
	}})
	send := func(body string) *gofi.InjectResponse {
		resp, err := m.Test(gofi.TestOptions{Method: "POST", Path: "/trip", Headers: map[string]string{"Content-Type": "application/json"}, Body: strings.NewReader(body)})
		assert.Nil(t, err)
		return resp
	}

	const body = `{"home":{"lat":6.5,"lng":3.4},"stops":[{"lat":1,"lng":2}]}`
	resp := send(body)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, body, strings.TrimSpace(string(resp.Body)))

	resp = send(`{"stops":[{"lat":1,"lng":2},{"lat":100,"lng":2}]}`)
	assert.Equal(t, 400, resp.StatusCode)
	assert.Contains(t, string(resp.Body), "request Body(stops.1.lat)")
}
