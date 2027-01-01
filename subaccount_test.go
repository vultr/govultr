package govultr

import (
	"net/http"
	"reflect"
	"testing"
)

func TestSubAccountServiceHandler_List(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/subaccounts", testJSONResponseHandlerFunc(http.StatusOK, `
{ 
	"subaccounts": [
		{ 
			"id": "cb676a46-66fd-4dfb-b839-443f2e6c0b60", 
			"email": "subaccount@vultr.com", 
			"subaccount_name": "Acme Widgets LLC", 
			"subaccount_id": "472924", 
			"activated": false, 
			"balance": 0, 
			"pending_charges": 0 
		}
	],
	"meta": {
		"total": 1,
		"links": {
			"next": "",
			"prev": ""
		}
	}
}`))

	sas, meta, _, err := client.SubAccount.List(ctx, nil)
	if err != nil {
		t.Errorf("SubAccount.List returned error: %v", err)
	}

	expected := []SubAccount{
		{
			ID:             "cb676a46-66fd-4dfb-b839-443f2e6c0b60",
			Email:          "subaccount@vultr.com",
			Name:           "Acme Widgets LLC",
			OtherID:        "472924",
			Activated:      false,
			Balance:        0,
			PendingCharges: 0,
		},
	}

	expectedMeta := &Meta{
		Total: 1,
		Links: &Links{},
	}

	if !reflect.DeepEqual(sas, expected) {
		t.Errorf("SubAccount.List returned %+v, expected %+v", sas, expected)
	}

	if !reflect.DeepEqual(meta, expectedMeta) {
		t.Errorf("SubAccount.List meta returned %+v, expected %+v", meta, expectedMeta)
	}
}

func TestSubAccountServiceHandler_List_Options(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/subaccounts", func(w http.ResponseWriter, r *http.Request) {
		if expected := "cursor=next-page&per_page=5"; r.URL.RawQuery != expected {
			t.Errorf("SubAccount.List query = %q, expected %q", r.URL.RawQuery, expected)
		}
		testJSONResponseHandlerFunc(http.StatusOK, `{"subaccounts": []}`)(w, r)
	})

	options := &ListOptions{PerPage: 5, Cursor: "next-page"}
	if _, _, _, err := client.SubAccount.List(ctx, options); err != nil {
		t.Errorf("SubAccount.List returned error: %v", err)
	}
}

func TestSubAccountServiceHandler_Create(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/subaccounts", testJSONResponseHandlerFunc(http.StatusCreated, `
{
	"subaccount": { 
		"id": "cb676a46-66fd-4dfb-b839-443f2e6c0b60", 
		"email": "subaccount@vultr.com", 
		"subaccount_name": "Acme Widgets LLC", 
		"subaccount_id": "472924", 
		"activated": false, 
		"balance": 0, 
		"pending_charges": 0 
	}
}`))

	saReq := &SubAccountReq{
		Email:   "subaccount@vultr.com",
		Name:    "Acme Widgets LLC",
		OtherID: "472924",
	}

	sa, _, err := client.SubAccount.Create(ctx, saReq)
	if err != nil {
		t.Errorf("SubAccount.Create returned error: %v", err)
	}

	expected := &SubAccount{
		ID:             "cb676a46-66fd-4dfb-b839-443f2e6c0b60",
		Email:          "subaccount@vultr.com",
		Name:           "Acme Widgets LLC",
		OtherID:        "472924",
		Activated:      false,
		Balance:        0,
		PendingCharges: 0,
	}

	if !reflect.DeepEqual(sa, expected) {
		t.Errorf("SubAccount.Create returned %+v, expected %+v", sa, expected)
	}
}
