package params

var plantMemo map[string]error

func bindBadPlant(err error) error {
	key := "plant"
	if err != nil {
		key = err.Error()
	}
	plantMemo[key] = err
	return err
}
