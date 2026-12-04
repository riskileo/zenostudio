package main; import ("net/http"; "fmt"); func main() { fmt.Println("Server aktif di http://127.0.0.1:5500"); http.ListenAndServe(":5500", http.FileServer(http.Dir("."))) }
