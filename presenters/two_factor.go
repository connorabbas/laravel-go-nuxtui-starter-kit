package presenters

type TwoFactorPage struct {
	TwoFactorEnabled bool `json:"twoFactorEnabled"`
	IsConfirming     bool `json:"isConfirming"`
}

type TwoFactorSetup struct {
	QRCode string `json:"qrCode"`
	Key    string `json:"key"`
}

func (TwoFactorPage) Component() string { return "settings/TwoFactor" }
