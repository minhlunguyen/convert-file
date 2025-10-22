package convert_video

type ConvertVideoDto struct {
	Path        string `json:"path" validate:"required"`
	CallbackUrl string `json:"callbackUrl" validate:"required"`
}
