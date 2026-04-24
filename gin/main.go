package main

type Param struct {
	key   string
	value string
}

type Params []Param

func (params Params) Get(name string) (string, bool) {
	for _, p := range params {
		if p.key == name {
			return p.value, true
		}
	}
	return "", false
}

func (params Params) ByName(name string) (str string) {
	str, _ = params.Get(name)
	return
}

func main() {

}
