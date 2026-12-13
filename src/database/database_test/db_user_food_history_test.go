package database_test

import (
	"karopon/src/database"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// foodHistory is two meals: one with 50 g of oats and 100 ml of milk, one with milk only.
type foodHistory struct {
	db       database.DB
	userID   int
	oats     database.TblUserFood
	both     int // the event log with oats and milk
	milkOnly int // the event log with milk only
}

func newFoodHistory(t *testing.T, db database.DB) foodHistory {

	ctx := t.Context()
	userID := getTestUser(t, db)

	oats := database.TblUserFood{UserID: userID, Name: "Oats", Unit: "g", Portion: 1, Carb: 0.6, Fibre: 0.1}
	id, err := db.AddUserFood(ctx, &oats)
	require.NoError(t, err)
	oats.ID = id

	milk := database.TblUserFood{UserID: userID, Name: "Milk", Unit: "ml", Portion: 1, Carb: 0.05}
	_, err = db.AddUserFood(ctx, &milk)
	require.NoError(t, err)

	eventID, err := db.AddUserEvent(ctx, &database.TblUserEvent{UserID: userID, Name: "Breakfast"})
	require.NoError(t, err)

	oatsLog := database.TblUserFoodLog{Name: "Oats", Unit: "g", Portion: 50, Carb: 30, Fibre: 5}
	milkLog := database.TblUserFoodLog{Name: "Milk", Unit: "ml", Portion: 100, Carb: 5}

	both, err := db.AddUserEventLogWith(
		ctx,
		&database.TblUserEventLog{UserID: userID, EventID: eventID},
		[]database.TblUserFoodLog{oatsLog, milkLog},
	)
	require.NoError(t, err)

	milkOnly, err := db.AddUserEventLogWith(
		ctx,
		&database.TblUserEventLog{UserID: userID, EventID: eventID},
		[]database.TblUserFoodLog{milkLog},
	)
	require.NoError(t, err)

	return foodHistory{db: db, userID: userID, oats: oats, both: both, milkOnly: milkOnly}
}

// meal loads an event log with its food logs, by food name.
func (h foodHistory) meal(t *testing.T, eventlogID int) (database.TblUserEventLog, map[string]database.TblUserFoodLog) {

	var eflog database.UserEventFoodLog
	require.NoError(t, h.db.LoadUserEventFoodLog(t.Context(), h.userID, eventlogID, &eflog))

	byName := map[string]database.TblUserFoodLog{}
	for _, f := range eflog.Foodlogs {
		byName[f.Name] = f
	}

	return eflog.Eventlog, byName
}

func testUpdateUserFoodRewritesHistory(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	h := newFoodHistory(t, newTestDB(t))

	// Given per 2 g, as a client might send before scaling; the meals use the per 1 g values.
	oats := h.oats
	oats.Name = "Rolled oats"
	oats.Portion = 2
	oats.Carb = 1.4
	oats.Fibre = 0.4
	oats.Protein = 0.2
	require.NoError(t, h.db.UpdateUserFood(t.Context(), true, &oats))

	eventlog, foods := h.meal(t, h.both)
	assert.InDelta(t, 35, foods["Rolled oats"].Carb, 0.001, "50 g at 0.7 carb per g")
	assert.InDelta(t, 10, foods["Rolled oats"].Fibre, 0.001)
	assert.InDelta(t, 5, foods["Rolled oats"].Protein, 0.001)
	assert.InDelta(t, 50, foods["Rolled oats"].Portion, 0.001, "the portion eaten stays")
	assert.InDelta(t, 5, foods["Milk"].Carb, 0.001, "other foods stay")
	assert.InDelta(t, 30, eventlog.NetCarbs, 0.001, "net carbs follow: (35 - 10) + 5")

	eventlog, _ = h.meal(t, h.milkOnly)
	assert.InDelta(t, 5, eventlog.NetCarbs, 0.001, "a meal without the food stays")

	assert.InDelta(t, 2.0, oats.Portion, 0, "the given food is not edited")
}

func testUpdateUserFoodKeepsHistory(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	h := newFoodHistory(t, newTestDB(t))

	oats := h.oats
	oats.Carb = 0.7
	require.NoError(t, h.db.UpdateUserFood(t.Context(), false, &oats))

	eventlog, foods := h.meal(t, h.both)
	assert.InDelta(t, 30, foods["Oats"].Carb, 0.001)
	assert.InDelta(t, 30, eventlog.NetCarbs, 0.001, "(30 - 5) + 5")
}

func testUpdateUserFoodNewUnitKeepsHistory(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	h := newFoodHistory(t, newTestDB(t))

	// Meals eaten in g cannot be read in cups.
	oats := h.oats
	oats.Unit = "cup"
	oats.Name = "Rolled oats"
	oats.Carb = 60
	require.NoError(t, h.db.UpdateUserFood(t.Context(), true, &oats))

	eventlog, foods := h.meal(t, h.both)
	assert.InDelta(t, 30, foods["Oats"].Carb, 0.001, "the name and macros stay")
	assert.InDelta(t, 30, eventlog.NetCarbs, 0.001)
}
