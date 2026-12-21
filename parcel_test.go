package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func openTestStore(t *testing.T) ParcelStore {
	t.Helper()
	data, err := os.ReadFile("tracker.db")
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "tracker.db")
	require.NoError(t, os.WriteFile(path, data, 0600))
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	require.NoError(t, db.Ping())
	return NewParcelStore(db)
}

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func addTestParcel(t *testing.T, store ParcelStore, parcel Parcel) Parcel {
	t.Helper()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Positive(t, id)
	parcel.Number = id
	return parcel
}

func TestAddGetDelete(t *testing.T) {
	store := openTestStore(t)
	parcel := addTestParcel(t, store, getTestParcel())
	got, err := store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, parcel, got)
	require.NoError(t, store.Delete(parcel.Number))
	_, err = store.Get(parcel.Number)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
	store := openTestStore(t)
	parcel := addTestParcel(t, store, getTestParcel())
	require.NoError(t, store.SetAddress(parcel.Number, "new test address"))
	got, err := store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, "new test address", got.Address)
	require.NoError(t, store.SetStatus(parcel.Number, ParcelStatusSent))
	require.NoError(t, store.SetAddress(parcel.Number, "forbidden address"))
	got, err = store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, "new test address", got.Address)
}

func TestSetStatus(t *testing.T) {
	store := openTestStore(t)
	parcel := addTestParcel(t, store, getTestParcel())
	require.NoError(t, store.SetStatus(parcel.Number, ParcelStatusSent))
	got, err := store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)
	require.NoError(t, store.Delete(parcel.Number))
	got, err = store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)
}

func TestGetByClient(t *testing.T) {
	store := openTestStore(t)
	var expected []Parcel
	for i := 0; i < 3; i++ {
		expected = append(expected, addTestParcel(t, store, getTestParcel()))
	}
	other := getTestParcel()
	other.Client++
	addTestParcel(t, store, other)
	got, err := store.GetByClient(expected[0].Client)
	require.NoError(t, err)
	require.ElementsMatch(t, expected, got)
}
