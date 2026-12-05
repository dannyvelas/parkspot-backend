package psql

import (
	"database/sql"
	"time"

	"github.com/dannyvelas/parkspot-backend/models"
)

type visitor struct {
	ID           string        `db:"id"`
	ResidentID   string        `db:"resident_id"`
	FirstName    string        `db:"first_name"`
	LastName     string        `db:"last_name"`
	Relationship string        `db:"relationship"`
	AccessStart  int64         `db:"access_start"`
	AccessEnd    sql.NullInt64 `db:"access_end"`
}

func (visitor visitor) toModels() models.Visitor {
	var accessEnd *time.Time
	if visitor.AccessEnd.Valid {
		t := time.Unix(visitor.AccessEnd.Int64, 0) // time.Unix() returns time in local tz
		accessEnd = &t
	}

	return models.Visitor{
		ID:           visitor.ID,
		ResidentID:   visitor.ResidentID,
		FirstName:    visitor.FirstName,
		LastName:     visitor.LastName,
		Relationship: visitor.Relationship,
		AccessStart:  time.Unix(visitor.AccessStart, 0), // time.Unix() returns time in local tz
		AccessEnd:    accessEnd,
	}
}

type visitorSlice []visitor

func (visitors visitorSlice) toModels() []models.Visitor {
	modelsVisitors := make([]models.Visitor, 0, len(visitors))
	for _, visitor := range visitors {
		modelsVisitors = append(modelsVisitors, visitor.toModels())
	}
	return modelsVisitors
}
