package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

var ErrNoAvailableCourier = errors.New("no available courier in area")

type Person struct {
	Name  string
	Phone string
}

type Courier struct {
	Person
	Vehicle   string
	Area      string
	Available bool
}

func (c *Courier) Label() string {
	return fmt.Sprintf("%s (%s)", c.Name, c.Vehicle)
}

func (c *Courier) ValidatePhone() error {
	if len(c.Phone) != 10 || !strings.HasPrefix(c.Phone, "09") {
		return fmt.Errorf("invalid phone format for courier %q", c.Name)
	}
	for _, r := range c.Phone {
		if !unicode.IsDigit(r) {
			return fmt.Errorf("non-digit character in phone for courier %q", c.Name)
		}
	}
	return nil
}

func AssignTo(couriers []Courier, area string) (Courier, error) {
	for _, c := range couriers {
		if c.Area == area && c.Available {
			return c, nil
		}
	}
	return Courier{}, fmt.Errorf("assign courier for area %q: %w", area, ErrNoAvailableCourier)
}

func main() {
	sample := Courier{
		Person:    Person{Name: "Dawit Tesfaye", Phone: "0911223344"},
		Vehicle:   "motorbike",
		Area:      "Bole",
		Available: true,
	}
	fmt.Printf("Sample courier: %+v\n", sample)

	roster := []Courier{
		{Person: Person{Name: "Dawit Tesfaye", Phone: "0911223344"}, Vehicle: "motorbike", Area: "Bole", Available: true},
		{Person: Person{Name: "Selamawit Bekele", Phone: "0922334455"}, Vehicle: "bicycle", Area: "Bole", Available: false},
		{Person: Person{Name: "Yohannes Alemu", Phone: "0933445566"}, Vehicle: "motorbike", Area: "Kazanchis", Available: false},
		{Person: Person{Name: "Hanna Girma", Phone: "0944556677"}, Vehicle: "scooter", Area: "Piassa", Available: true},
		{Person: Person{Name: "Biniyam Tadesse", Phone: "0955667788"}, Vehicle: "motorbike", Area: "Megenagna", Available: true},
		{Person: Person{Name: "Meron Kebede", Phone: "0966778899"}, Vehicle: "bicycle", Area: "Kazanchis", Available: true},
	}

	byArea := make(map[string][]string)
	for i := range roster {
		if err := roster[i].ValidatePhone(); err != nil {
			fmt.Println("Phone validation warning:", err)
		}
		status := "busy"
		if roster[i].Available {
			status = "available"
		}
		entry := fmt.Sprintf("%s [%s]", roster[i].Label(), status)
		byArea[roster[i].Area] = append(byArea[roster[i].Area], entry)
	}

	areas := make([]string, 0, len(byArea))
	for area := range byArea {
		areas = append(areas, area)
	}
	sort.Strings(areas)

	fmt.Println("=== Courier Roster by Area ===")
	for _, area := range areas {
		names := append([]string(nil), byArea[area]...)
		sort.Strings(names)
		fmt.Printf("%s: %s\n", area, strings.Join(names, ", "))
	}

	for _, targetArea := range []string{"Bole", "Piassa", "UnservedZone"} {
		assigned, err := AssignTo(roster, targetArea)
		if err != nil {
			if errors.Is(err, ErrNoAvailableCourier) {
				fmt.Printf("Assignment for %s failed: no free courier available.\n", targetArea)
			} else {
				fmt.Printf("Assignment for %s error: %v\n", targetArea, err)
			}
			continue
		}
		fmt.Printf("Assigned to %s: %s\n", targetArea, assigned.Label())
	}
}
