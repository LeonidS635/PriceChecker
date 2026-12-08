package searchqueue_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
)

const (
	testTaskJSON = `{
		"task_id":"00000000-0000-4000-8000-000000000001",
		"search_id":"00000000-0000-4000-8000-000000000002",
		"user_id":"00000000-0000-4000-8000-000000000003",
		"site_id":1,
		"part_number":"ABC-123"
	}`
	testResultIDs = `
		"task_id":"00000000-0000-4000-8000-000000000001",
		"search_id":"00000000-0000-4000-8000-000000000002"`
	testOfferJSON = `{
		"part_number":"ABC-123",
		"description":"Bearing",
		"price":{"dollars":12,"cents":50},
		"qty":0,
		"condition_code":2,
		"warehouse":"Paris",
		"lead_time":"2 days",
		"interchangeable":["ABC-124"],
		"other_information":["Certificate included"]
	}`
)

func TestTaskMessage_Validate(t *testing.T) {
	t.Parallel()

	valid := testTaskMessage()
	testCases := []struct {
		name       string
		taskID     uuid.UUID
		searchID   uuid.UUID
		userID     uuid.UUID
		partNumber string
		wantErr    bool
	}{
		{
			name:       "accepts_valid_task",
			taskID:     valid.TaskID,
			searchID:   valid.SearchID,
			userID:     valid.UserID,
			partNumber: valid.PartNumber,
		},
		{
			name:       "rejects_missing_task_id",
			searchID:   valid.SearchID,
			userID:     valid.UserID,
			partNumber: valid.PartNumber,
			wantErr:    true,
		},
		{
			name:       "rejects_missing_search_id",
			taskID:     valid.TaskID,
			userID:     valid.UserID,
			partNumber: valid.PartNumber,
			wantErr:    true,
		},
		{
			name:       "rejects_missing_user_id",
			taskID:     valid.TaskID,
			searchID:   valid.SearchID,
			partNumber: valid.PartNumber,
			wantErr:    true,
		},
		{
			name:     "rejects_missing_part_number",
			taskID:   valid.TaskID,
			searchID: valid.SearchID,
			userID:   valid.UserID,
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			msg := searchqueue.TaskMessage{
				TaskID:     tc.taskID,
				SearchID:   tc.searchID,
				UserID:     tc.userID,
				SiteID:     1,
				PartNumber: tc.partNumber,
			}

			err := msg.Validate()

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestResultMessage_Validate(t *testing.T) {
	t.Parallel()

	valid := testTaskMessage()
	testCases := []struct {
		name      string
		taskID    uuid.UUID
		searchID  uuid.UUID
		offers    []searchqueue.OfferMessage
		resultErr *searchqueue.ResultErrorMsg
		wantErr   bool
	}{
		{
			name:     "accepts_success_without_offers",
			taskID:   valid.TaskID,
			searchID: valid.SearchID,
		},
		{
			name:     "accepts_success_with_offers",
			taskID:   valid.TaskID,
			searchID: valid.SearchID,
			offers:   []searchqueue.OfferMessage{{PartNumber: "ABC-123"}},
		},
		{
			name:      "accepts_error_without_offers",
			taskID:    valid.TaskID,
			searchID:  valid.SearchID,
			resultErr: &searchqueue.ResultErrorMsg{Code: "timeout", Message: "Search timed out"},
		},
		{
			name:      "accepts_error_with_empty_offers",
			taskID:    valid.TaskID,
			searchID:  valid.SearchID,
			offers:    []searchqueue.OfferMessage{},
			resultErr: &searchqueue.ResultErrorMsg{Code: "timeout", Message: "Search timed out"},
		},
		{
			name:     "rejects_missing_task_id",
			searchID: valid.SearchID,
			wantErr:  true,
		},
		{
			name:    "rejects_missing_search_id",
			taskID:  valid.TaskID,
			wantErr: true,
		},
		{
			name:      "rejects_missing_error_code",
			taskID:    valid.TaskID,
			searchID:  valid.SearchID,
			resultErr: &searchqueue.ResultErrorMsg{Message: "Search timed out"},
			wantErr:   true,
		},
		{
			name:      "rejects_missing_error_message",
			taskID:    valid.TaskID,
			searchID:  valid.SearchID,
			resultErr: &searchqueue.ResultErrorMsg{Code: "timeout"},
			wantErr:   true,
		},
		{
			name:      "rejects_offers_with_error",
			taskID:    valid.TaskID,
			searchID:  valid.SearchID,
			offers:    []searchqueue.OfferMessage{{PartNumber: "ABC-123"}},
			resultErr: &searchqueue.ResultErrorMsg{Code: "timeout", Message: "Search timed out"},
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			msg := searchqueue.ResultMessage{
				TaskID:   tc.taskID,
				SearchID: tc.searchID,
				Offers:   tc.offers,
				Error:    tc.resultErr,
			}

			err := msg.Validate()

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestEncodeTask(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		msg     searchqueue.TaskMessage
		want    string
		wantErr bool
	}{
		{
			name: "encodes_task",
			msg:  testTaskMessage(),
			want: testTaskJSON,
		},
		{
			name:    "rejects_invalid_task",
			msg:     searchqueue.TaskMessage{},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := searchqueue.EncodeTask(tc.msg)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}

func TestDecodeTask(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		data    string
		want    searchqueue.TaskMessage
		wantErr bool
	}{
		{
			name: "decodes_task",
			data: testTaskJSON,
			want: testTaskMessage(),
		},
		{
			name:    "rejects_malformed_json",
			data:    `{"task_id":`,
			wantErr: true,
		},
		{
			name:    "rejects_invalid_uuid",
			data:    `{"task_id":"invalid"}`,
			wantErr: true,
		},
		{
			name:    "rejects_invalid_task",
			data:    `{"task_id":"00000000-0000-4000-8000-000000000001"}`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := searchqueue.DecodeTask([]byte(tc.data))

			if tc.wantErr {
				assert.Error(t, err)
				assert.Equal(t, searchqueue.TaskMessage{}, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestEncodeResult(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		offers    []searchqueue.OfferMessage
		resultErr *searchqueue.ResultErrorMsg
		want      string
		wantErr   bool
	}{
		{
			name: "encodes_nil_offers_as_null",
			want: `{` + testResultIDs + `,"offers":null}`,
		},
		{
			name:   "encodes_empty_offers_as_array",
			offers: []searchqueue.OfferMessage{},
			want:   `{` + testResultIDs + `,"offers":[]}`,
		},
		{
			name:   "encodes_offer_fields",
			offers: []searchqueue.OfferMessage{testOfferMessage()},
			want:   `{` + testResultIDs + `,"offers":[` + testOfferJSON + `]}`,
		},
		{
			name:      "encodes_error",
			resultErr: &searchqueue.ResultErrorMsg{Code: "timeout", Message: "Search timed out"},
			want:      `{` + testResultIDs + `,"offers":null,"error":{"code":"timeout","message":"Search timed out"}}`,
		},
		{
			name:      "rejects_invalid_result",
			resultErr: &searchqueue.ResultErrorMsg{},
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				task = testTaskMessage()
				msg  = searchqueue.ResultMessage{
					TaskID:   task.TaskID,
					SearchID: task.SearchID,
					Offers:   tc.offers,
					Error:    tc.resultErr,
				}
			)

			got, err := searchqueue.EncodeResult(msg)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}

func TestDecodeResult(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		data          string
		wantOffers    []searchqueue.OfferMessage
		wantResultErr *searchqueue.ResultErrorMsg
		wantErr       bool
	}{
		{
			name: "preserves_null_offers",
			data: `{` + testResultIDs + `,"offers":null}`,
		},
		{
			name: "leaves_missing_offers_nil",
			data: `{` + testResultIDs + `}`,
		},
		{
			name:       "preserves_empty_offers",
			data:       `{` + testResultIDs + `,"offers":[]}`,
			wantOffers: []searchqueue.OfferMessage{},
		},
		{
			name:       "decodes_offer_fields",
			data:       `{` + testResultIDs + `,"offers":[` + testOfferJSON + `]}`,
			wantOffers: []searchqueue.OfferMessage{testOfferMessage()},
		},
		{
			name:          "decodes_error",
			data:          `{` + testResultIDs + `,"offers":null,"error":{"code":"timeout","message":"Search timed out"}}`,
			wantResultErr: &searchqueue.ResultErrorMsg{Code: "timeout", Message: "Search timed out"},
		},
		{
			name:    "rejects_malformed_json",
			data:    `{"task_id":`,
			wantErr: true,
		},
		{
			name:    "rejects_invalid_result",
			data:    `{` + testResultIDs + `,"error":{}}`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				task = testTaskMessage()
				want = searchqueue.ResultMessage{
					TaskID:   task.TaskID,
					SearchID: task.SearchID,
					Offers:   tc.wantOffers,
					Error:    tc.wantResultErr,
				}
			)

			got, err := searchqueue.DecodeResult([]byte(tc.data))

			if tc.wantErr {
				assert.Error(t, err)
				assert.Equal(t, searchqueue.ResultMessage{}, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func testTaskMessage() searchqueue.TaskMessage {
	return searchqueue.TaskMessage{
		TaskID:     uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		SearchID:   uuid.MustParse("00000000-0000-4000-8000-000000000002"),
		UserID:     uuid.MustParse("00000000-0000-4000-8000-000000000003"),
		SiteID:     1,
		PartNumber: "ABC-123",
	}
}

func testOfferMessage() searchqueue.OfferMessage {
	return searchqueue.OfferMessage{
		PartNumber:       "ABC-123",
		Description:      new("Bearing"),
		Price:            &searchqueue.PriceMessage{Dollars: 12, Cents: 50},
		QTY:              new(int32(0)),
		ConditionCode:    new(int32(2)),
		Warehouse:        new("Paris"),
		LeadTime:         new("2 days"),
		Interchangeable:  []string{"ABC-124"},
		OtherInformation: []string{"Certificate included"},
	}
}
