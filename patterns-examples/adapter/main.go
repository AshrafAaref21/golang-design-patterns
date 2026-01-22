package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type DataInterface interface {
	GetData() (*Todo, error)
}

type RemoteService struct {
	Remote DataInterface
}

func (rs *RemoteService) CallRemoteService() (*Todo, error) {
	return rs.Remote.GetData()
}

type JsonBackend struct{}

func (jb *JsonBackend) GetData() (*Todo, error) {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		log.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	var todo Todo
	err = json.Unmarshal(body, &todo)
	if err != nil {
		// log.Fatal(err)
		return nil, err
	}
	return &todo, nil
}

func main() {
	// No adapter
	todo := getRemoteData()
	fmt.Println("TODO Without Adapter:\t", todo.Title)

	jsBackend := JsonBackend{}
	rs := &RemoteService{Remote: &jsBackend}
	tdFromJSON, _ := rs.Remote.GetData()
	fmt.Println("TODO With Adapter:\t", tdFromJSON.Title)
}

func getRemoteData() *Todo {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		log.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	var todo Todo
	err = json.Unmarshal(body, &todo)
	if err != nil {
		log.Fatal(err)
	}
	return &todo
}
