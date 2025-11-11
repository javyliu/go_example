package xmls

import (
	"encoding/xml"
	"fmt"
)

type Plant struct {
	XMLName xml.Name `xml:"plant"`
	Id      int      `xml:"id,attr"`
	Name    string   `xml:"name"`
	Origin  []string `xml:"origin"`
}

func (p Plant) String() string {
	return fmt.Sprintf("Plant Id: %d, Name: %s, Origin: %s", p.Id, p.Name, p.Origin)
}

func Txmls() {
	fmt.Println("-----------------------")
	coffee := &Plant{Id: 1, Name: "Coffee", Origin: []string{"Ethiopia", "Brazil"}}

	out, _ := xml.MarshalIndent(coffee, " ", "  ")
	fmt.Println(string(out))

	fmt.Println("----------with header-------------")

	fmt.Println(xml.Header + string(out))

	var p Plant
	if err := xml.Unmarshal(out, &p); err != nil {
		fmt.Println(err)
	}
	fmt.Println(p)

	fmt.Println("------------tomato-----------")

	tomato := &Plant{Id: 81, Name: "Tomato", Origin: []string{"Mexico", "California", "Bolivia"}}

	type Nesting struct {
		XMLName xml.Name `xml:"nesting"`
		Plants  []*Plant `xml:"parent>child>plant"`
	}

	nesting := &Nesting{}
	nesting.Plants = []*Plant{coffee, tomato}

	out, _ = xml.MarshalIndent(nesting, " ", "  ")
	fmt.Println(xml.Header + string(out))

}
