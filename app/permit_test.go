package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type permitTestSuite struct {
	suite.Suite
	container       testcontainers.Container
	database        psql.Database
	permitService   PermitService
	residentService ResidentService

	// this map is shared between multiple tests so it is kept here
	desiredPermits map[string]models.Permit
}

func TestPermitRouter(t *testing.T) {
	suite.Run(t, new(permitTestSuite))
}

func (suite *permitTestSuite) SetupSuite() {
	// configure and start container
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	// save container in suite struct so we can terminate it on suite teardown
	suite.container = container
	suite.database = database

	// service dependency
	carService := NewCarService(database.CarRepo())
	suite.residentService = NewResidentService(database.ResidentRepo())
	suite.permitService = NewPermitService(database.PermitRepo(), database.ResidentRepo(), carService)

	{ // create residents
		if _, err := suite.residentService.Create(testActor, models.TestResident); err != nil {
			suite.TearDownSuite()
			suite.T().Fatalf("tearing down because failed to create resident: %v", err)
		}

		if _, err := suite.residentService.Create(testActor, models.TestResidentUnlimDays); err != nil {
			suite.TearDownSuite()
			suite.T().Fatalf("tearing down because failed to create resident: %v", err)
		}
	}

	// create car
	_, err = carService.Create(testActor, models.TestCar)
	if err != nil {
		suite.TearDownSuite()
		suite.T().Fatalf("tearing down because failed to create resident: %v", err)
	}

	// for testing whether resident/car days are added/subtracted correctly across separate funcs
	suite.desiredPermits = map[string]models.Permit{
		"NoUnlimDays,NoException": activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID}, 0),
		"UnlimDays,NoException":   activeFor24Hrs(models.Permit{ResidentID: models.TestResidentUnlimDays.ID, CarID: models.TestCar.ID}, 0),
		"NoUnlimDays,Exception":   activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID, ExceptionReason: "some exception reason"}, 0),
		"UnlimDays,Exception":     activeFor24Hrs(models.Permit{ResidentID: models.TestResidentUnlimDays.ID, CarID: models.TestCar.ID, ExceptionReason: "some exception reason"}, 0),
	}
}

func (suite *permitTestSuite) TearDownSuite() {
	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *permitTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("permit"); err != nil {
		suite.T().Fatalf("encountered error resetting permit repo in-between tests: %v", err)
	}
}

func (suite *permitTestSuite) TestCreate_ResidentMultipleActivePermits() {
	_, err := suite.permitService.Create(testActor, activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID}, 0))
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating permit before test: %v", err))
	}

	// initalize resident permits, each w a different car to eachother and to permitOne.
	// these are created 2 and 4 hours after the original permit, respectively
	resPermitTwo := activeFor24Hrs(
		models.Permit{ResidentID: models.TestResident.ID, LicensePlate: "two", Color: "two", Make: "two", Model: "two"},
		2,
	)
	resPermitThree := activeFor24Hrs(
		models.Permit{ResidentID: models.TestResident.ID, LicensePlate: "three", Color: "three", Make: "three", Model: "three"},
		4,
	)

	type createPermitTest struct {
		name       string
		permit     models.Permit
		shouldBeOk bool
	}
	tests := []createPermitTest{
		{"resident second permit", resPermitTwo, true}, {"resident third permit", resPermitThree, false},
	}

	// see which permit creations succeed/fail
	for _, test := range tests {
		_, err := suite.permitService.Create(testActor, test.permit)
		if err != nil && test.shouldBeOk {
			suite.NoError(fmt.Errorf("%s failed: Error creating permit when it should've been okay: %v", test.name, err))
		} else if err == nil && !test.shouldBeOk {
			suite.NoError(fmt.Errorf("%s failed: Permit was created when it shouldn't have", test.name))
		}
		// else: test passed: err == nil and should be okay OR err != nil and shouldn't be okay
	}
}

func (suite *permitTestSuite) TestCreate_CarTwoActivePermits() {
	ogPermit, err := suite.permitService.Create(testActor, activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID}, 0))
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating permit before test: %v", err))
	}

	permitSameCar := activeFor24Hrs(
		models.Permit{ResidentID: models.TestResident.ID, CarID: ogPermit.CarID},
		2,
	)

	_, err = suite.permitService.Create(testActor, permitSameCar)
	require.NotNil(suite.T(), err)
	require.ErrorIs(suite.T(), err, CarActivePermit{}, "expected error to be car active permit")
}

func (suite *permitTestSuite) TestCreate_SameLicensePlateDifferentResident_Positive() {
	residentAPermit := activeFor24Hrs(models.Permit{
		ResidentID:   models.TestResident.ID,
		LicensePlate: "sharedLP",
		Color:        "colorA",
		Make:         "makeA",
		Model:        "modelA",
	}, 0)
	createdAPermit, err := suite.permitService.Create(testActor, residentAPermit)
	require.NoError(suite.T(), err, "failed creating permit for resident A")

	residentBPermit := activeFor24Hrs(models.Permit{
		ResidentID:   models.TestResidentUnlimDays.ID,
		LicensePlate: "sharedLP",
		Color:        "colorB",
		Make:         "makeB",
		Model:        "modelB",
	}, 48)
	createdBPermit, err := suite.permitService.Create(testActor, residentBPermit)
	require.NoError(suite.T(), err, "resident B should be able to create a permit for a car with the same licensePlate as resident A's car")
	require.Equal(suite.T(), "colorB", createdBPermit.Color, "resident B's permit should reflect resident B's own car fields, not resident A's")
	require.Equal(suite.T(), "makeB", createdBPermit.Make, "resident B's permit should reflect resident B's own car fields, not resident A's")
	require.Equal(suite.T(), "modelB", createdBPermit.Model, "resident B's permit should reflect resident B's own car fields, not resident A's")
	require.NotEqual(suite.T(), createdAPermit.CarID, createdBPermit.CarID, "resident B should get their own car row, not resident A's")
}

func (suite *permitTestSuite) TestCreate_NonexistentCarID_Negative() {
	desiredPermit := activeFor24Hrs(models.Permit{
		ResidentID:   models.TestResident.ID,
		CarID:        "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		LicensePlate: "staleLP",
		Color:        "color",
		Make:         "make",
		Model:        "model",
	}, 0)

	_, err := suite.permitService.Create(testActor, desiredPermit)
	require.NotNil(suite.T(), err)
	require.ErrorIs(suite.T(), err, CarForPermitDNE{}, "expected a nonexistent CarID to error out instead of silently creating an unrelated car")
}

func (suite *permitTestSuite) TestCreate_CarInvalidFields() {
	// define permit that will create a new car
	desiredPermit := models.Permit{
		ResidentID:   models.TestResident.ID,
		LicensePlate: "L`~`P",
		Color:        "\"color\"",
		Make:         "M@ke",
		Model:        "m*del",
	}

	_, err := suite.permitService.Create(testActor, activeFor24Hrs(desiredPermit, 0))
	require.NotNil(suite.T(), err)

	var invalidFields InvalidFields
	require.ErrorAs(suite.T(), err, &invalidFields, "expected error to be InvalidFields")
}

func (suite *permitTestSuite) TestCreate_NoStartNoEnd_ErrMissing() {
	desiredPermit := models.Permit{
		ResidentID:   models.TestResident.ID,
		LicensePlate: "lp2",
		Color:        "color",
		Make:         "make",
		Model:        "model",
	}

	var invalidFields InvalidFields
	_, err := suite.permitService.Create(testActor, desiredPermit)
	require.ErrorAs(suite.T(), err, &invalidFields, "expected error to be InvalidFields")
}

func (suite *permitTestSuite) fillResidentDays(residentID, licensePlatePrefix string, targetDays int) []int {
	residentBefore, err := suite.residentService.GetOne(testActor, residentID)
	require.NoError(suite.T(), err)

	remaining := targetDays - *residentBefore.AmtParkingDaysUsed
	start := time.Now().Add(-365 * 24 * time.Hour).Truncate(time.Second)

	var createdIDs []int
	for i := 0; remaining > 0; i++ {
		length := min(remaining, config.MaxPermitLength)

		filler := models.Permit{
			ResidentID:   residentID,
			LicensePlate: fmt.Sprintf("%s%d", licensePlatePrefix, i),
			Color:        "color", Make: "make", Model: "model",
			StartDate: start,
			EndDate:   start.Add(time.Duration(length) * 24 * time.Hour),
		}
		created, err := suite.permitService.Create(testActor, filler)
		require.NoError(suite.T(), err, "failed filling resident's days before the real test")
		createdIDs = append(createdIDs, created.ID)

		start = start.Add(time.Duration(length) * 24 * time.Hour)
		remaining -= length
	}

	return createdIDs
}

func (suite *permitTestSuite) TestCreate_ResidentAlreadyAtMaxDays_Negative() {
	fillerIDs := suite.fillResidentDays(models.TestResident.ID, "rdq1", config.MaxParkingDays)
	defer func() {
		for _, id := range fillerIDs {
			require.NoError(suite.T(), suite.permitService.Delete(testActor, id))
		}
	}()

	overflowPermit := activeFor24Hrs(models.Permit{
		ResidentID: models.TestResident.ID, LicensePlate: "rdq2", Color: "color", Make: "make", Model: "model",
	}, 0)
	_, err := suite.permitService.Create(testActor, overflowPermit)
	require.ErrorIs(suite.T(), err, EntityDaysTooLong{Entity: "resident", AmtDaysUsed: config.MaxParkingDays, MaxDays: config.MaxParkingDays})
}

func (suite *permitTestSuite) TestCreate_PermitPushesResidentOverMaxDays_Negative() {
	daysUsedAfterFiller := config.MaxParkingDays - 1
	fillerIDs := suite.fillResidentDays(models.TestResident.ID, "rdq3", daysUsedAfterFiller)
	defer func() {
		for _, id := range fillerIDs {
			require.NoError(suite.T(), suite.permitService.Delete(testActor, id))
		}
	}()

	overflowPermit := activeFor24Hrs(models.Permit{
		ResidentID: models.TestResident.ID, LicensePlate: "rdq4", Color: "color", Make: "make", Model: "model",
	}, 0)
	overflowPermit.EndDate = overflowPermit.StartDate.Add(2 * 24 * time.Hour)
	_, err := suite.permitService.Create(testActor, overflowPermit)
	require.ErrorIs(suite.T(), err, PermitPlusEntityDaysTooLong{Entity: "resident", AmtDaysUsed: daysUsedAfterFiller, MaxDays: config.MaxParkingDays})
}

func (suite *permitTestSuite) TestCreate_AddsResDays() {
	for testName, desiredPermit := range suite.desiredPermits {
		residentBefore, err := suite.residentService.GetOne(testActor, desiredPermit.ResidentID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		createdPermit, err := suite.permitService.Create(testActor, desiredPermit)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		residentNow, err := suite.residentService.GetOne(testActor, desiredPermit.ResidentID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		shouldAddDays := desiredPermit.ResidentID == models.TestResident.ID && desiredPermit.ExceptionReason == ""

		amtDaysAddedToRes := *residentNow.AmtParkingDaysUsed - *residentBefore.AmtParkingDaysUsed
		permitLength := util.GetAmtDays(desiredPermit.StartDate, desiredPermit.EndDate)
		if !shouldAddDays && amtDaysAddedToRes != 0 {
			err := fmt.Errorf("%s failed: added %d days when it shouldn't have. Permit length was: %d", testName, amtDaysAddedToRes, permitLength)
			require.NoError(suite.T(), err)
		} else if shouldAddDays && amtDaysAddedToRes != permitLength {
			err := fmt.Errorf("%s failed: added incorrect amount of days: %d instead of %d", testName, amtDaysAddedToRes, permitLength)
			require.NoError(suite.T(), err)
		}

		err = suite.permitService.Delete(testActor, createdPermit.ID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: deleting test permit failed: %v", testName, err))
		}
	}
}

func (suite *permitTestSuite) TestDelete_SubtractsResDays() {
	for testName, desiredPermit := range suite.desiredPermits {
		residentBefore, err := suite.residentService.GetOne(testActor, desiredPermit.ResidentID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		createdPermit, err := suite.permitService.Create(testActor, desiredPermit)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		err = suite.permitService.Delete(testActor, createdPermit.ID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		residentNow, err := suite.residentService.GetOne(testActor, desiredPermit.ResidentID)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		if *residentBefore.AmtParkingDaysUsed != *residentNow.AmtParkingDaysUsed {
			require.NoError(suite.T(), fmt.Errorf("%s failed: did not subract days. Resident has %d instead of %d", testName, *residentNow.AmtParkingDaysUsed, *residentBefore.AmtParkingDaysUsed))
		}
	}
}

func (suite *permitTestSuite) TestDelete_AddsCarDays() {
}

func (suite *permitTestSuite) TestDelete_SubtractsCarDays() {
}

func (suite *permitTestSuite) TestCreate_AllFieldsMatch() {
}

func (suite *permitTestSuite) TestGetActivePermitsOfResident_Postive() {
	createdPermit, err := suite.permitService.Create(testActor, activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID}, 0))
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating permit before test: %v", err))
	}

	permits, err := suite.permitService.GetAll(testActor, models.PermitFilter{Status: models.ActiveStatus, ResidentID: util.ToPtr(models.TestResident.ID)}, Pagination{Limit: config.MaxLimit, Reversed: true})
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), permits.Records, "length of permits should not be zero")

	last := permits.Records[len(permits.Records)-1]

	require.Equal(suite.T(), createdPermit.ResidentID, last.ResidentID)
	require.Equal(suite.T(), createdPermit.LicensePlate, last.LicensePlate)
	require.Empty(suite.T(), cmp.Diff(createdPermit.StartDate, last.StartDate))
	require.Empty(suite.T(), cmp.Diff(createdPermit.EndDate, last.EndDate))
}

func (suite *permitTestSuite) TestGetMaxExceptions_Positive() {
	createdPermit, err := suite.permitService.Create(testActor, activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID, ExceptionReason: "an exception reason here"}, 0))
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating permit before test: %v", err))
	}

	permits, err := suite.permitService.GetAll(testActor, models.PermitFilter{Status: models.ExceptionStatus, ResidentID: util.ToPtr(models.TestResident.ID)}, Pagination{Limit: config.MaxLimit, Reversed: true})
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), permits.Records, "length of permits should not be zero")

	if permits.Metadata.TotalAmount < config.MaxLimit {
		suite.Equal(permits.Metadata.TotalAmount, len(permits.Records), "The amount of records reported in metadata is lower than limit, so the amount of records in the payload should be equal to metadata.totalAmount")
	}

	last := permits.Records[len(permits.Records)-1]

	require.Equal(suite.T(), createdPermit.ResidentID, last.ResidentID)
	require.Equal(suite.T(), createdPermit.LicensePlate, last.LicensePlate)
	require.Empty(suite.T(), cmp.Diff(createdPermit.StartDate, last.StartDate))
	require.Empty(suite.T(), cmp.Diff(createdPermit.EndDate, last.EndDate))
}

func (suite *permitTestSuite) TestGetMaxExpired_Positive() {
	const twentyOneDays = 21 * 24
	createdPermit, err := suite.permitService.Create(testActor, activeFor24Hrs(models.Permit{ResidentID: models.TestResident.ID, CarID: models.TestCar.ID}, -twentyOneDays))
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating permit before test: %v", err))
	}

	permits, err := suite.permitService.GetAll(testActor, models.PermitFilter{Status: models.ExpiredStatus, ResidentID: util.ToPtr(models.TestResident.ID)}, Pagination{Limit: config.MaxLimit, Reversed: true})
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), permits.Records, "length of permits should not be zero")

	if permits.Metadata.TotalAmount < config.MaxLimit {
		suite.Equal(permits.Metadata.TotalAmount, len(permits.Records), "The amount of records reported in metadata is lower than limit, so the amount of records in the payload should be equal to metadata.totalAmount")
	}

	last := permits.Records[len(permits.Records)-1]

	require.Equal(suite.T(), createdPermit.ResidentID, last.ResidentID)
	require.Equal(suite.T(), createdPermit.LicensePlate, last.LicensePlate)
	require.Empty(suite.T(), cmp.Diff(createdPermit.StartDate, last.StartDate))
	require.Empty(suite.T(), cmp.Diff(createdPermit.EndDate, last.EndDate))
}

func (suite *permitTestSuite) TestUpdate_NonexistentPermit_Negative() {
	_, err := suite.permitService.Update(testActor, models.PermitPatch{ID: 999999, Color: util.ToPtr("color")})
	require.ErrorIs(suite.T(), err, NotFound{Resource: "permit"}, "expected updating a nonexistent permit to return NotFound")
}

// helpers
func activeFor24Hrs(permit models.Permit, offset time.Duration) models.Permit {
	permit.StartDate = time.Now().Add(time.Hour * offset).Truncate(time.Second)
	permit.EndDate = permit.StartDate.Add(time.Hour * 24)
	return permit
}
