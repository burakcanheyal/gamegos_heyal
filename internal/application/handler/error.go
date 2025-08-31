package handler

type ApplicationError struct {
	Result  string `json:"result"`
	Message string `json:"message"`
}

func ErrorInJson() ApplicationError {
	return ApplicationError{Result: "Hata", Message: "Sistem Arızası"}
}

func ErrorInternal() ApplicationError {
	return ApplicationError{Result: "Hata", Message: "Beklenmeyen bir hata oluştu, lütfen tekrar deneyin"}
}

func MissingId() ApplicationError {
	return ApplicationError{Result: "Hata", Message: "Id parametresi eksik. Lütfen doldurup tekrar deneyin"}
}

func FalseIdFormat() ApplicationError {
	return ApplicationError{Result: "Hata", Message: "Id parametresinin formatı hatalı. Lütfen düzeltip tekrar deneyin"}
}

func StatusNotFound() ApplicationError {
	return ApplicationError{Result: "Hata", Message: "Aradığınız kayıt bulunamadı"}
}
