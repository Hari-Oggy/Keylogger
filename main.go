// package main

// import (
// 	"fmt"
// 	"hareesh/myproject/malutils"
// 	"net/http"
// 	"os"
// 	"runtime"

// 	// "github.com/localtunnel/go-localtunnel"
// )

// func main() {
	
	
// 	demo := `
// 	help----- go run main.go help
// 	Usage: go run main.go -s <ip> 
// 		   go run main.go -dns <domain> // for getting the  ip of domain

// 	# if your are you using 1st one its is cmd execution server
// 		you can access via curl
	
	
// 	`

// 	val := os.Args
// 	if len(val) < 2 || val[1] == "help" {
// 		fmt.Println(demo)

// 		return
// 	} else if val[1] == "-dns" {
// 		malutils.Dns(val[2])
// 	} else if val[1] == "-s" {
// 		ip, err := malutils.GetPrimaryIPv4()
// 		if err != nil {
// 			fmt.Println("error:", err)
// 		} else {
// 			fmt.Println("Primary IPv4:", ip)
// 		}
// 		lish(ip, 8080)
// 	}
// 	malutils.KeyViewerLives()

// }

// var CertFile string = "./cert.pem"
// var KeyFile string = "./key.pem"

// func lish(ip string, port int) {
// 	//

// 	conn := fmt.Sprintf("%s:%v", ip, port)
// 	http.HandleFunc("/hello", malutils.MalExec)
// 	err := http.ListenAndServeTLS(conn, CertFile, KeyFile, nil)
// 	if err != nil {
// 		fmt.Println("ListenAndServeTLS error  ", err)
// 	}

// }


