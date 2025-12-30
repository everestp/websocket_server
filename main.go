package main

import (
	"fmt"
	"net/http"
	
	"time"

	"github.com/gorilla/websocket"
)

func main(){
	http.HandleFunc("/wss", handleWebsocket)
	fmt.Print("WebSocket  server is started")
	if err := http.ListenAndServe(":8080", nil); err != nil{
		fmt.Println("Error starting the web server",err)
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},

}



func  handleWebsocket(w http.ResponseWriter , r *http.Request){
	conn , err :=upgrader.Upgrade(w, r , nil)
	if err != nil{
		fmt.Println("Error upgrading connection",err)
		return
	}
	defer conn.Close()
	fmt.Println("Client connected")
	for {
	 messageType , message  , err := conn.ReadMessage()
	 if err != nil{
		fmt.Println("Error reading  message", err)
		
	 }
fmt.Println("Message Recieved :",string(message))
time.Sleep(3*time.Second)
if err := conn.WriteMessage(messageType, ); err != nil{
fmt.Println("Erro  writing the message")
 break
}


	}

}
