package error_handler

import "testing"

func TestNormalizeValidationMessageAmount(t *testing.T) {
	got := normalizeValidationMessage("invalid UserPaymentReq.Amount: value must be inside range (0, 100)")
	want := "invalid amount: value must be inside range (0, 100)"

	if got != want {
		t.Fatalf("unexpected normalized message:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestNormalizeValidationMessageUserID(t *testing.T) {
	got := normalizeValidationMessage("invalid UserTransactionReq.UserId: value length must be at least 1 runes")
	want := "invalid user_id: value length must be at least 1 runes"

	if got != want {
		t.Fatalf("unexpected normalized message:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestNormalizeValidationMessageLeavesNonValidationText(t *testing.T) {
	got := normalizeValidationMessage("Not Found")
	if got != "Not Found" {
		t.Fatalf("expected non-validation text to be unchanged, got %q", got)
	}
}

func TestNormalizeValidationMessageHandlesMultipleParts(t *testing.T) {
	input := "invalid UserPaymentReq.Amount: value must be inside range (0, 100); invalid UserTransactionReq.UserId: value length must be at least 1 runes"
	want := "invalid amount: value must be inside range (0, 100); invalid user_id: value length must be at least 1 runes"

	got := normalizeValidationMessage(input)
	if got != want {
		t.Fatalf("unexpected normalized message:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestNormalizeValidationMessageHandlesKeyForVariant(t *testing.T) {
	got := normalizeValidationMessage("invalid key for UserPaymentReq.Amount: value must be inside range (0, 100)")
	want := "invalid key for amount: value must be inside range (0, 100)"

	if got != want {
		t.Fatalf("unexpected normalized message:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestNormalizeValidationMessageNestedBatchError(t *testing.T) {
	input := "invalid BatchCreateVehicleModelReq.Items[0]: embedded message failed validation | caused by: invalid CreateVehicleModelItem.VehicleModel: value length must be between 1 and 255 runes, inclusive"
	want := "invalid vehicle_model: value length must be between 1 and 255 runes, inclusive"

	got := normalizeValidationMessage(input)
	if got != want {
		t.Fatalf("unexpected normalized message:\nwant: %q\ngot:  %q", want, got)
	}
}
