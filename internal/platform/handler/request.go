package handler

// InvalidJSONBodyError hides the decoder's message, which can echo the request body; the
// cause is still logged.
func InvalidJSONBodyError(cause error) error {
	return ErrorWithMessage(CodeValidationFailed,
		"request body is not valid JSON for this endpoint", cause)
}
