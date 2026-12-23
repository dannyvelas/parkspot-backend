package models

type Car struct {
	ID           string `json:"id"`
	ResidentID   string `json:"residentID"`
	LicensePlate string `json:"licensePlate"`
	Color        string `json:"color"`
	Make         string `json:"make"`
	Model        string `json:"model"`
}

func NewCar(id, residentID, licensePlate, color, make, model string) Car {
	return Car{
		ID:           id,
		ResidentID:   residentID,
		LicensePlate: licensePlate,
		Color:        color,
		Make:         make,
		Model:        model,
	}
}

type CarPatch struct {
	ID           string  `json:"id"`
	LicensePlate *string `json:"licensePlate"`
	Color        *string `json:"color"`
	Make         *string `json:"make"`
	Model        *string `json:"model"`
}

type CarFilter struct {
	ResidentID   *string
	LicensePlate *string
	Color        *string
	Make         *string
	Model        *string
	Search       string
}

func (c Car) Equal(other Car) bool {
	if c.ID != other.ID {
		return false
	} else if c.ResidentID != other.ResidentID {
		return false
	} else if c.LicensePlate != other.LicensePlate {
		return false
	} else if c.Color != other.Color {
		return false
	} else if c.Make != other.Make {
		return false
	} else if c.Model != other.Model {
		return false
	}

	return true
}
