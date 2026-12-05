package app

import (
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/stretchr/testify/require"
)

func TestCreateVisitorValidator(t *testing.T) {
	baseVisitor := models.Visitor{
		FirstName:    "First",
		LastName:     "Last",
		Relationship: "fam/fri",
		AccessStart:  time.Now(),
	}

	now := time.Now()
	before := now.Add(-time.Hour)
	after := now.Add(time.Hour)

	tests := map[string]struct {
		visitor   models.Visitor
		expectErr bool
	}{
		"nil accessEnd (forever) is valid": {
			visitor:   withAccessWindow(baseVisitor, now, nil),
			expectErr: false,
		},
		"accessEnd after accessStart is valid": {
			visitor:   withAccessWindow(baseVisitor, now, &after),
			expectErr: false,
		},
		"accessEnd before accessStart is invalid": {
			visitor:   withAccessWindow(baseVisitor, now, &before),
			expectErr: true,
		},
		"accessEnd equal to accessStart is invalid": {
			visitor:   withAccessWindow(baseVisitor, now, &now),
			expectErr: true,
		},
	}

	for testName, test := range tests {
		t.Run(testName, func(t *testing.T) {
			err := createVisitorValidator.run(test.visitor)
			if test.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func withAccessWindow(visitor models.Visitor, accessStart time.Time, accessEnd *time.Time) models.Visitor {
	visitor.AccessStart = accessStart
	visitor.AccessEnd = accessEnd
	return visitor
}
