package main
func main() {
	todos := Todos{}
	storage := NewStorage[Todos]("todo.json")
	storage.Load(&todos)
	cmdFlags := NewCmdFlag()
	cmdFlags.Excecute(&todos)
	todos.add("Study Go")
	todos.add("Hello Go")
	todos.edit(0, "Mother")
	todos.toggle(0)
	todos.delete(0)
	todos.print()
	storage.save(todos)
}