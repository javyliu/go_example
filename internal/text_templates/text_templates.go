package texttemplates

import (
	"os"
	"text/template"
)

func TTextTemplate() {
	t1 := template.New("t1")
	t1, err := t1.Parse("Hello, {{.Name}}!\n")
	if err != nil {
		panic(err)
	}

	// t1 = template.Must(t1.Parse("也可以使用Must函数，以便在Parse返回错误时引发panic, 这对于一些不可预知的模板错误很有用，比如模板中的语法错误。Hello, {{.Name}}!\n"))
	t1.Execute(os.Stdout, struct{ Name string }{"Gopher"})

	t2 := template.New("t2")
	t2, err = t2.Parse("Hello, {{.}}!\n")
	if err != nil {
		panic(err)
	}
	t2.Execute(os.Stdout, 5)
	t2.Execute(os.Stdout, []string{"one", "two", "three"})

	t3 := template.New("t3")
	t3, err = t3.Parse("Range: \n{{range .}} {{.}} hello {{.}}!\n {{end}}\n")
	if err != nil {
		panic(err)
	}
	t3.Execute(os.Stdout, []string{"one", "two", "three"})

	t4 := template.New("t4")
	t4, err = t4.Parse("{{if . -}} yes {{else -}} no {{end}}\n")
	if err != nil {
		panic(err)
	}
	t4.Execute(os.Stdout, true)
	t4.Execute(os.Stdout, false)
}
