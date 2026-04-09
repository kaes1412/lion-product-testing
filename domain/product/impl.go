package product

import "errors"

func (p *Product) Validate() error {
	if p.Name == "" {
		return errors.New("name is required")
	}
	if p.Price <= 0 {
		return errors.New("price must be greater than 0")
	}
	switch p.Type {
	case Sayuran, Protein, Buah, Snack:
		return nil
	default:
		return errors.New("invalid product type")
	}
}
