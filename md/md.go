package md

type CreateUser struct {
	UserName string `json:"username" validate:"required,alphanum"`
	Password string `json:"password" validate:"required,min=8"`
	Tasks    int    `json:"tasks"`
}
type LoginUser struct {
	UserName string `json:"username" validate:"required,alphanum"`
	Password string `json:"password" validate:"required,min=8"`
}

type Task struct {
	UserName string `json:"username" bson:"username"`
	TaskName string `json:"taskname" bson:"taskname"`
	IsDone   bool   `json:"isdone" bson:"isdone"`
	DueDate  string `json:"duedate" bson:"duedate"`
}

type UpdateTask struct {
	TaskName    string `json:"taskname" bson:"taskname"`
	NewTaskName string `json:"newtaskname" bson:"newtaskname"`
	DueDate     string `json:"duedate" bson:"duedate"`
}
type MarkTask struct {
	TaskName string `json:"taskname" bson:"taskname"`
	IsDone   bool   `json:"isdone" bson:"isdone"`
}
