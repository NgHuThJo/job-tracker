package misc

func OptToPtr[T any, R any](opt interface{ Get() (T, bool) }, conv func(T) R) *R {
	if v, ok := opt.Get(); ok {
		res := conv(v)
		return &res
	}

	return nil
}

func OptToValue[T any, R any](opt interface{ Get() (T, bool) }, defaultValue R, conv func(T) R) R {
	if v, ok := opt.Get(); ok {
		res := conv(v)
		return res
	}

	return defaultValue
}

func PtrToValue[T any, R any](ptr *T, defaultValue R, conv func(T) R) R {
	if ptr != nil {
		return conv(*ptr)
	}

	return defaultValue
}
