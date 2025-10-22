package convert_file

type ConvertFileDto struct {
	Path        string `json:"path" validate:"required"`
	CallbackUrl string `json:"callbackUrl" validate:"required"`
}
