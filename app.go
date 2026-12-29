package main 


import 
(
	"fmt"
	//"strings"
	"os"
	"appweb/network"
    "appweb/tests"
)
func App  (user string ) string  {

	if user   != "ayoub"  {
		return "error "
	}else  {
		return  "ayoub"   +  string("smayen")
	}
}
func main (){
    fmt.Println("***************************")
	fmt.Println("hello world")
    s := "hello  golang programming"
	fmt.Println (s)
	text := "Hello from Golang!\n"
	fmt.Println(App  ("ayoub"))
	 err := os.WriteFile(
        "output.txt",
        []byte(text),
        0644,
    )

    if err != nil {
        panic(err)
    }
	name := "Ayoub"
    age := 30

    result := fmt.Sprintf(
        "Name: %s, Age: %d",
        name,
        age,
    )

    fmt.Println(result)
    network.Network()
    fmt.Println("***************************")
    res:=tests.Test("ayoub")
    fmt.Println(res)
}