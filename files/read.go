package files 

import  (
	"bufio"
	"fmt"
	"os"
)

func Readfile(fileName string) {
	file ,err := os.Open(fileName)
	if er!= nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

    for scanner.Scan() {

        line := scanner.Text()

        fmt.Println(line)
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }

}