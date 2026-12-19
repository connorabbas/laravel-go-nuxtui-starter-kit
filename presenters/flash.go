package presenters

type FlashPresentation string

const (
	FlashToast FlashPresentation = "toast"
	FlashAlert FlashPresentation = "alert"
)

type FlashTone string

const (
	ToneSuccess FlashTone = "success"
	ToneInfo    FlashTone = "info"
	ToneWarning FlashTone = "warning"
	ToneError   FlashTone = "error"
)

type Flash struct {
	ID           string            `json:"id"`
	Presentation FlashPresentation `json:"presentation"`
	Tone         FlashTone         `json:"tone"`
	Message      string            `json:"message"`
}
