package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"
)

var action = []string{
	"logged in",
	"logged out",
	"create record",
	"update record",
	"delete record",
}

type User struct {
	id    int
	email string
	logs  []logItem
}
type logItem struct {
	action    string
	timestamp time.Time
}

func (u User) GetActivityInfo() string {
	out := fmt.Sprintf("ID %d | Email %s\nActivity log:\n", u.id, u.email)
	for i, item := range u.logs {
		out += fmt.Sprintf("%d. [%s] at %s\n", i+1, item.action, item.timestamp.Format("2006-01-02 15:04:05"))
	}
	return out

}

func main() {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	wg := &sync.WaitGroup{}
	t := time.Now()
	users := generateUsers(10, r)

	for _, user := range users {
		wg.Add(1)
		go saveUserInfo(user, wg)
	}
	wg.Wait()

	fmt.Println("Time", time.Since(t).Seconds())
}
func saveUserInfo(user User, wg *sync.WaitGroup) error {
	fmt.Printf("Writing info to file: %d\n", user.id)

	filename := fmt.Sprintf("logs/uid_%d.txt", user.id)
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		log.Fatal(err)
	}

	_, err = file.WriteString(user.GetActivityInfo())
	if err != nil {
		return err
	}

	wg.Done()
	return nil

}

func generateUsers(count int, r *rand.Rand) []User {
	users := make([]User, count)
	for i := 0; i < count; i++ {
		users[i] = User{
			id:    i + 1,
			email: fmt.Sprintf("pupkin%d@gmail.com", i+1),
			logs:  generateLogs(1+r.Intn(10), r),
		}
	}
	return users
}

func generateLogs(count int, r *rand.Rand) []logItem {
	logs := make([]logItem, count)
	for i := 0; i < count; i++ {
		logs[i] = logItem{
			timestamp: time.Now(),
			action:    action[r.Intn(len(action)-1)],
		}
	}
	return logs
}
