package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	clientID := 1

	client, err := selectClient(db, clientID)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, clientID, client.ID)
	assert.NotEmpty(t, client.FIO)
	assert.NotEmpty(t, client.Login)
	assert.NotEmpty(t, client.Birthday)
	assert.NotEmpty(t, client.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	clientID := -1

	client, err := selectClient(db, clientID)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	assert.Empty(t, client.ID)
	assert.Empty(t, client.FIO)
	assert.Empty(t, client.Login)
	assert.Empty(t, client.Birthday)
	assert.Empty(t, client.Email)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	if err != nil {
		t.Fatal(err)
	}
	assert.NotZero(t, id)

	cl.ID = id

	selectedClient, err := selectClient(db, id)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, cl, selectedClient)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	if err != nil {
		t.Fatal(err)
	}
	assert.NotZero(t, id)

	_, err = selectClient(db, id)
	if err != nil {
		t.Fatal(err)
	}

	err = deleteClient(db, id)
	if err != nil {
		t.Fatal(err)
	}

	_, err = selectClient(db, id)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
