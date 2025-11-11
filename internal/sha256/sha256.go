package sha256

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
)

func TSha256() {
	fmt.Println("---------------------------")
	s := "sha256 this string"
	h := sha256.New()

	h.Write([]byte(s))

	v := h.Sum(nil)
	fmt.Println(v)
	fmt.Printf("%x\n", v)
	v2 := sha256.Sum256([]byte(s))
	fmt.Println("direct by sha256.Sum256([]byte(s))")
	fmt.Println(v2)
	fmt.Printf("%x\n", v2)

	h1 := sha512.New()
	h1.Write([]byte(s))
	fmt.Printf("%x\n", h1.Sum(nil))
	v1 := fmt.Sprintf("%x", h1.Sum(nil))
	fmt.Println(v1)

	fmt.Println("-------------base64--------------")
	data := "abc123!?$*&()'-=@~"
	sEnd := base64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(sEnd)

	sDec, _ := base64.StdEncoding.DecodeString(sEnd)
	fmt.Println(string(sDec), sDec)

	uEnc := base64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println(uEnc)
	uDec, _ := base64.URLEncoding.DecodeString(uEnc)
	fmt.Println(string(uDec), uDec)

}
