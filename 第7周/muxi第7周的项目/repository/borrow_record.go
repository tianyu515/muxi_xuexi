package repository
import(
	"library_system/model"
)

func BorrowBook(user *model.Users,book *model.Book) error {
	return db.Model(user).Association("Books").Append(book)
}

func ReturnBook(user *model.Users,book *model.Book) error {
	return db.Model(user).Association("Books").Delete(book)
}