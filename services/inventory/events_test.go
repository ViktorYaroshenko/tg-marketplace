package main

import (
	"testing"
	"time"
)

func TestDecodeEvent(t *testing.T) {

	tests := []struct {
		name    string
		data    []byte
		want    StockAddRequested
		wantErr bool
	}{
		{
			name: "valid JSON",
			data: []byte(`{
        "event_id": "1170482e-5716-547b-a5cf-717935c1bb8b",
        "product_name": "Яблоки",
        "quantity": 10,
        "requested_at": "2026-12-21T09:00:00Z"
    }`),
			want: StockAddRequested{
				EventID:     "1170482e-5716-547b-a5cf-717935c1bb8b",
				ProductName: "Яблоки",
				Quantity:    10,
				RequestedAt: time.Date(
					2026, time.December, 21,
					9, 0, 0, 0, time.UTC,
				),
			},
			wantErr: false,
		},
		{
			name: "invalid JSON",
			data: []byte(`{
        "product_name": "Яблоки"
        "quantity": 10
    }`),
			wantErr: true,
		},
		{
			name: "invalid quantity type",
			data: []byte(`{
        "event_id": "1170482e-5716-547b-a5cf-717935c1bb8b",
        "product_name": "Яблоки",
        "quantity": "10",
        "requested_at": "2026-12-21T09:00:00Z"
    }`),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			event, err := DecodeEvent(tt.data)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}
			if event.ProductName != tt.want.ProductName {
				t.Errorf("expected %q, got %q",
					tt.want.ProductName, event.ProductName)
			}
			if event.EventID != tt.want.EventID {
				t.Errorf("expected %q, got %q",
					tt.want.EventID, event.EventID)
			}
			if event.Quantity != tt.want.Quantity {
				t.Errorf("expected %d, got %d",
					tt.want.Quantity, event.Quantity)
			}
			if !event.RequestedAt.Equal(tt.want.RequestedAt) {
				t.Errorf("expected %v, got %v",
					tt.want.RequestedAt, event.RequestedAt)
			}

		})
	}
}

func TestValidateEvent(t *testing.T) {
	validEvent := StockAddRequested{
		EventID:     "1170482e-5716-547b-a5cf-717935c1bb8b",
		ProductName: "Яблоки",
		Quantity:    10,
		RequestedAt: time.Date(
			2026, time.December, 21,
			9, 0, 0, 0, time.UTC,
		),
	}
	emptyNameEvent := validEvent
	emptyNameEvent.ProductName = ""

	spaceNameEvent := validEvent
	spaceNameEvent.ProductName = "     "

	zeroQuantityEvent := validEvent
	zeroQuantityEvent.Quantity = 0

	negativeQuantityEvent := validEvent
	negativeQuantityEvent.Quantity = -1

	invalidUUIDEvent := validEvent
	invalidUUIDEvent.EventID = "not-a-uuid"

	zeroRequestTimeEvent := validEvent
	zeroRequestTimeEvent.RequestedAt = time.Time{}
	tests := []struct {
		name    string
		event   StockAddRequested
		wantErr bool
	}{
		{
			name:    "valid event",
			event:   validEvent,
			wantErr: false,
		},
		{
			name:    "empty product name",
			event:   emptyNameEvent,
			wantErr: true,
		},
		{
			name:    "whitespace product name",
			event:   spaceNameEvent,
			wantErr: true,
		},
		{
			name:    "zero quantity	",
			event:   zeroQuantityEvent,
			wantErr: true,
		},
		{
			name:    "negative quantity	",
			event:   negativeQuantityEvent,
			wantErr: true,
		},
		{
			name:    "invalid UUID",
			event:   invalidUUIDEvent,
			wantErr: true,
		},
		{
			name:    "zero request time",
			event:   zeroRequestTimeEvent,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			err := ValidateEvent(tt.event)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v",
					err, tt.wantErr)
			}
		})
	}

}
