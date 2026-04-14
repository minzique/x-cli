package api

import "testing"

func TestParseGraphQLRequestURL(t *testing.T) {
	queryID, operationName, ok := parseGraphQLRequestURL("https://x.com/i/api/graphql/YCrjINs3IPbkSl5FQf_tpA/Bookmarks?variables=%7B%22count%22%3A20%7D")
	if !ok {
		t.Fatal("expected parseGraphQLRequestURL to parse graphQL request URL")
	}
	if queryID != "YCrjINs3IPbkSl5FQf_tpA" {
		t.Fatalf("unexpected query id: %q", queryID)
	}
	if operationName != "Bookmarks" {
		t.Fatalf("unexpected operation name: %q", operationName)
	}
}
