package jsons

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type response1 struct {
	Page   int
	Fruits []string
}

type response2 struct {
	Page   int      `json:"page" xml:"page"`
	Fruits []string `json:"fruits" xml:"fruits>fruit"`
}

func TJsons() {
	fmt.Println("--------------------Jsons--------------------")
	blob, _ := json.Marshal(true)
	fmt.Println(string(blob))

	intB, _ := json.Marshal(1)
	fmt.Println(string(intB))

	strB, _ := json.Marshal("gopher")
	fmt.Println(string(strB))

	fltB, _ := json.Marshal(3.14)
	fmt.Println(string(fltB))

	slcD := []string{"apple", "peach", "pear"}
	slcB, _ := json.Marshal(slcD)
	fmt.Println(string(slcB))

	mapD := map[string]int{"apple": 5, "lettuce": 7}
	mapB, _ := json.Marshal(mapD)
	fmt.Println(string(mapB))

	res1D := &response1{
		Page:   1,
		Fruits: []string{"apple", "peach", "pear"},
	}
	res1B, _ := json.Marshal(res1D)
	fmt.Println(string(res1B))

	res2D := &response2{
		Page:   1,
		Fruits: []string{"apple", "peach", "pear"},
	}
	res2B, _ := json.Marshal(res2D)
	fmt.Println(string(res2B))

	byt := []byte(`{"num":6.13,"str":["a","b"]}`)
	var dat map[string]any
	if err := json.Unmarshal(byt, &dat); err != nil {
		fmt.Println("error:", err)
		panic(err)
	}
	fmt.Println(dat)

	num := dat["num"].(float64)
	fmt.Println(num)

	strs := dat["str"].([]any)
	fmt.Println(strs[0])

	str := `{"page": 1, "fruits": ["apple", "peach"]}`
	res := response2{}
	json.Unmarshal([]byte(str), &res)
	fmt.Println(res)

	fmt.Println(res.Fruits[0])

	enc := json.NewEncoder(os.Stdout)
	d := map[string]int{"apple": 5, "lettuce": 7}
	enc.Encode(d)

	dec := json.NewDecoder(strings.NewReader(str))
	res1 := &response1{}
	dec.Decode(res1)
	fmt.Println(res1.Page, res1.Fruits)

	fmt.Println("解码时会忽略首写字母大小写")
	dec = json.NewDecoder(strings.NewReader(string("{\"Page\": 1, \"Fruits\": [\"apple\", \"peach\"]}")))
	res3 := &response2{}
	dec.Decode(&res3)
	fmt.Println(res3.Page, res3.Fruits) // 1 .Fruits

}
