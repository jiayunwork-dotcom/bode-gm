package tf

var badMemo map[string]error

func BindBadTF(err error) error {
	key := "tf"
	if err != nil {
		key = err.Error()
	}
	badMemo[key] = err
	return err
}
