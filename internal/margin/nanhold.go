package margin

var nanMemo map[string]error

func bindNaNMargin(err error) error {
	key := "tf"
	if err != nil {
		key = err.Error()
	}
	nanMemo[key] = err
	return err
}
