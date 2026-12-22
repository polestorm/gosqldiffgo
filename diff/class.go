package diff

import (
	"strings"

	"github.com/polestorm/gosqldiffgo/schema"
)

// Ten plik jest jedynym miejscem, które ocenia zmianę typu kolumny (ADR 0001 pkt 4, pytanie otwarte 4).

// TypeChange says what changing the type of a column from old to new can do to the values in it, and why.
// The verdict looks at the neutral descriptions: wider is safe, narrower depends on the data, and a change
// that cuts text, drops a fraction or needs a conversion that may not exist is destructive.
func TypeChange(old, new schema.Type) (Class, string) {
	const (
		wider     = "every value of the old type fits the new one"
		converted = "every value of the old type has an exact form in the new one"
		engine    = "the kind of type stays the same, but the engine has to convert every value"
	)
	bits := func(t schema.Type) int {
		if t.Bits == 0 {
			return 64
		}
		return t.Bits
	}
	if old.Kind == new.Kind {
		switch old.Kind {
		case schema.Text, schema.Binary:
			switch {
			case new.Length == 0, old.Length > 0 && new.Length >= old.Length:
				return Safe, wider
			}
			return Destructive, "longer values would be cut or refused"
		case schema.Integer:
			if bits(new) < bits(old) {
				return Data, "the change fails when a number does not fit the narrower type"
			}
			if strings.Contains(old.Native, "unsigned") != strings.Contains(new.Native, "unsigned") {
				return Data, "the change fails when a number is outside the range of the new type"
			}
			return Safe, wider
		case schema.Decimal:
			switch {
			case new.Precision == 0:
				return Safe, wider
			case old.Precision == 0:
				return Destructive, "numbers with more digits would be rounded or refused"
			case new.Scale < old.Scale:
				return Destructive, "digits after the point would be cut"
			case new.Precision-new.Scale < old.Precision-old.Scale:
				return Data, "the change fails when a number has too many digits before the point"
			}
			return Safe, wider
		case schema.Float:
			if bits(new) < bits(old) {
				return Destructive, "numbers would lose precision"
			}
			return Safe, wider
		}
		return Data, engine
	}
	switch {
	case new.Kind == schema.Text && old.Kind != schema.Binary && old.Kind != schema.Other:
		if new.Length == 0 || new.Length >= 64 {
			return Safe, "every value can be written as text"
		}
		return Data, "the change fails when the text form of a value is longer than the column"
	case old.Kind == schema.Boolean && new.Kind == schema.Integer:
		return Safe, converted
	case old.Kind == schema.Date && new.Kind == schema.DateTime:
		return Safe, converted
	case old.Kind == schema.Integer && new.Kind == schema.Decimal:
		if new.Precision == 0 || new.Precision-new.Scale >= 19 {
			return Safe, converted
		}
		return Data, "the change fails when a number has too many digits"
	case old.Kind == schema.Integer && new.Kind == schema.Float:
		return Data, "large numbers lose their last digits"
	case old.Kind == schema.DateTime && new.Kind == schema.Date:
		return Destructive, "the time of day is lost"
	case (old.Kind == schema.Decimal || old.Kind == schema.Float) && new.Kind == schema.Integer:
		return Destructive, "the fraction is lost"
	}
	return Destructive, "there is no sure conversion from " + old.Kind.String() + " to " + new.Kind.String()
}
