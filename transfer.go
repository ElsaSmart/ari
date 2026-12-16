package ari

// TransferState describes the state of a transfer request on a channel
type TransferState string

const (
	// TransferStateAnswered indicates the transfer request on the channel worked
	TransferStateAnswered TransferState = "channel_answered"

	// TransferStateFailed indicates the transfer request on the channel failed
	TransferStateFailed TransferState = "channel_declined"

	// TransferStateProgress indicates the transfer request on the channel is in progress
	TransferStateProgress TransferState = "channel_progress"

	// TransferStateUnavailable indicates the transfer request on the channel is unavailable
	TransferStateUnavailable TransferState = "channel_unavailable"
)
