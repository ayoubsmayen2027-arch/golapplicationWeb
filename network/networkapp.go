
package network

import (
    "fmt"
    "net"
    "os/exec"
	"os"
)

func Command(name string, args ...string) string {

    cmd := exec.Command(name, args...)

    output, err := cmd.CombinedOutput()

    if err != nil {
        return fmt.Sprintf("Error: %v\n%s", err, output)
    }

    return string(output)
}

func Network() {

    fmt.Println("================================")
    fmt.Println("       NETWORK MONITOR")
    fmt.Println("================================")

    interfaces, err := net.Interfaces()
    if err != nil {
        fmt.Println(err)
        return
    }
	
    // Network interfaces
    for _, iface := range interfaces {

        fmt.Println("\nInterface:", iface.Name)
        fmt.Println("MAC:", iface.HardwareAddr)
        fmt.Println("MTU:", iface.MTU)
        fmt.Println("Status:", iface.Flags)

		text :=  fmt.Sprintf("\nInterface: %s  / MAC: %s MTU : %d , status : %d ",iface.Name,iface.HardwareAddr,iface.MTU,iface.Flags)


     

		err1 := os.WriteFile(
        "network.txt",
        []byte(text),
        0644,
    )

    if err1 != nil {
        fmt.Println(err1)
        return
    }


        addrs, _ := iface.Addrs()

        for _, addr := range addrs {
            fmt.Println("IP:", addr)
        }
    }

    // Windows IP configuration
    fmt.Println("\n===== IP CONFIGURATION =====")

    fmt.Println(Command("ipconfig", "/all"))

    // WiFi information
    fmt.Println("\n===== WIFI INTERFACES =====")

    fmt.Println(Command(
        "netsh", "wlan", "show", "interfaces",
    ))

}
