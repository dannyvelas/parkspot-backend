package app

import (
	"fmt"
	"testing"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type residentTestSuite struct {
	suite.Suite
	residentService ResidentService
}

func TestResidentService(t *testing.T) {
	suite.Run(t, new(residentTestSuite))
}

func (suite *residentTestSuite) SetupTest() {
	residentRepo := storage.NewResidentRepoMock()
	suite.residentService = NewResidentService(&residentRepo)
}

func (suite *residentTestSuite) TestCreate_ResidentDuplicateEmail_Negative() {
	resident1 := models.Resident{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "email@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}
	residentSameEmail := models.Resident{
		ID:        "B1111111",
		FirstName: "second",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "email@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}

	_, err := suite.residentService.Create(testActor, resident1)
	require.NoError(suite.T(), err, "error creating resident when setting up test")

	_, err = suite.residentService.Create(testActor, residentSameEmail)
	require.NotNil(suite.T(), err, "successfully created resident with duplicate email when it shouldn't have")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)

	suite.Contains(got.Resource, "ID or email")
}

func (suite *residentTestSuite) TestCreate_ResidentDuplicateID_Negative() {
	resident1 := models.Resident{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "email1@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}
	residentSameID := models.Resident{
		ID:        "B0000000",
		FirstName: "second",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "email2@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}

	_, err := suite.residentService.Create(testActor, resident1)
	require.NoError(suite.T(), err, "error creating resident when setting up test")

	_, err = suite.residentService.Create(testActor, residentSameID)
	require.NotNil(suite.T(), err, "successfully created resident with duplicate ID when it shouldn't have")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)

	suite.Contains(got.Resource, "ID or email")
}

func (suite *residentTestSuite) TestEdit_ResidentDuplicateEmail_Negative() {
	residentA := models.Resident{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "emailA@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}
	residentB := models.Resident{
		ID:        "B1111111",
		FirstName: "second",
		LastName:  "resident",
		Phone:     "123456789",
		Email:     "emailB@example.com",
		Password:  "password",
		UnlimDays: util.ToPtr(false),
	}

	_, err := suite.residentService.Create(testActor, residentA)
	require.NoError(suite.T(), err, "error creating resident when setting up test")
	_, err = suite.residentService.Create(testActor, residentB)
	require.NoError(suite.T(), err, "error creating resident when setting up test")

	_, err = suite.residentService.Update(testActor, models.ResidentPatch{ID: residentB.ID, Email: util.ToPtr(residentA.Email)})
	require.NotNil(suite.T(), err, "successfully updated resident to a duplicate email when it shouldn't have")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)

	suite.Contains(got.Resource, "email")
}

func (suite *residentTestSuite) TestEdit_Resident_Positive() {
	residentToEdit := models.Resident{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "last",
		Phone:     "1234567890",
		Email:     "email@example.com",
		Password:  "notapassword",
	}

	// set up a table of tests
	type test struct {
		argument models.ResidentPatch
		expected models.Resident
	}
	tests := map[string]test{
		"firstName":                  {argument: models.ResidentPatch{ID: residentToEdit.ID, FirstName: util.ToPtr("NEWFIRST")}},
		"firstName, lastName":        {argument: models.ResidentPatch{ID: residentToEdit.ID, FirstName: util.ToPtr("NEWFIRST"), LastName: util.ToPtr("NEWLAST")}},
		"firstName, lastName, phone": {argument: models.ResidentPatch{ID: residentToEdit.ID, FirstName: util.ToPtr("NEWFIRST"), LastName: util.ToPtr("NEWLAST"), Phone: util.ToPtr("06181999")}},
		"unlimDays":                  {argument: models.ResidentPatch{ID: residentToEdit.ID, UnlimDays: util.ToPtr(true)}},
		"amtParkingDaysUsed":         {argument: models.ResidentPatch{ID: residentToEdit.ID, AmtParkingDaysUsed: util.ToPtr(42)}},
	}
	for testName, test_ := range tests {
		expected := residentToEdit
		if test_.argument.FirstName != nil {
			expected.FirstName = *test_.argument.FirstName
		}
		if test_.argument.LastName != nil {
			expected.LastName = *test_.argument.LastName
		}
		if test_.argument.Phone != nil {
			expected.Phone = *test_.argument.Phone
		}
		if test_.argument.Email != nil {
			expected.Email = *test_.argument.Email
		}
		tests[testName] = test{argument: test_.argument, expected: expected}
	}

	// this func will execute one row of above table
	executeTest := func(test test) error {
		result, err := suite.residentService.Update(testActor, test.argument)
		if err != nil {
			return fmt.Errorf("error making request: %v", err)
		}

		suite.Equal(test.expected.ID, result.ID)
		suite.Equal(test.expected.FirstName, result.FirstName)
		suite.Equal(test.expected.LastName, result.LastName)
		suite.Equal(test.expected.Phone, result.Phone)
		suite.Equal(test.expected.Email, result.Email)
		// passwords changes will be checked in another test, they require slightly different logic

		return nil
	}

	for testName, test := range tests {
		_, err := suite.residentService.Create(testActor, residentToEdit)
		require.NoError(suite.T(), err, "error creating test resident before running test")

		if err := executeTest(test); err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		err = suite.residentService.Delete(testActor, residentToEdit.ID)
		require.NoError(suite.T(), err, "error deleting test resident after running test")
	}
}

func (suite *residentTestSuite) TestEdit_ResidentDNE_Negative() {
	residentThatDNE := models.ResidentPatch{ID: "B0000000", FirstName: util.ToPtr("NEWFIRST")}

	_, err := suite.residentService.Update(testActor, residentThatDNE)
	require.NotNil(suite.T(), err, "no error encountered when editing a non-existing resident")

	var notFound NotFound
	require.ErrorAs(suite.T(), err, &notFound, "couldn't cast error to NotFound. Error is: %v", err)

	suite.Equal("resident", notFound.Resource)
}
