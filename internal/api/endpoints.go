package api

// EndpointDef describes a GraphQL endpoint's operation details.
type EndpointDef struct {
	// QueryID is the hash-like identifier in the URL path. Rotates on X deploys.
	QueryID         string
	OperationName   string
	Method          string // "GET" or "POST"
	HasFeatures     bool
	HasFieldToggles bool
}

// Endpoints maps operation names to their definitions.
// QueryIDs rotate on X deploys. The baked values are only a baseline.
// `x-cli query-ids refresh` captures newer values from X bundles and authenticated routes,
// persists them at `~/.x-cli/query_ids.json`, and `NewClient()` automatically applies the cache.
var Endpoints = map[string]EndpointDef{
	"HomeTimeline": {
		QueryID:         "y7EXm-q2D84r46khKFkSBA",
		OperationName:   "HomeTimeline",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"HomeLatestTimeline": {
		QueryID:         "2ee46L1AFXmnTa0EvUog-Q",
		OperationName:   "HomeLatestTimeline",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"UserTweets": {
		QueryID:         "x3B_xLqC0yZawOB7WQhaVQ",
		OperationName:   "UserTweets",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"UserTweetsAndReplies": {
		QueryID:         "peEfJv5QXlXXlCECOPtHOQ",
		OperationName:   "UserTweetsAndReplies",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"TweetDetail": {
		QueryID:         "9rs110LSoPARDs61WOBZ7A",
		OperationName:   "TweetDetail",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"SearchTimeline": {
		QueryID:         "pCd62NDD9dlCDgEGgEVHMg",
		OperationName:   "SearchTimeline",
		Method:          "POST",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"UserByScreenName": {
		QueryID:         "IGgvgiOx4QZndDHuD3x9TQ",
		OperationName:   "UserByScreenName",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"UsersByRestIds": {
		QueryID:         "8OKmcyotfczJb44QTTu5tQ",
		OperationName:   "UsersByRestIds",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"Followers": {
		QueryID:         "-WcGoRt8IQuPm-l1ymgy6g",
		OperationName:   "Followers",
		Method:          "POST",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"Following": {
		QueryID:         "vWCjN9gcTJiXzzMPR5Oxzw",
		OperationName:   "Following",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"BlueVerifiedFollowers": {
		QueryID:         "lsph9HGDm9-osG2BJO8RFg",
		OperationName:   "BlueVerifiedFollowers",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
	"Bookmarks": {
		QueryID:         "YCrjINs3IPbkSl5FQf_tpA",
		OperationName:   "Bookmarks",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: false,
	},
	"BookmarkSearchTimeline": {
		QueryID:         "v8WqjYtOA2VZXidz0tEZgQ",
		OperationName:   "BookmarkSearchTimeline",
		Method:          "GET",
		HasFeatures:     true,
		HasFieldToggles: true,
	},
}
