package db

// khoi tao co so du lieu
// dau _ de Go biet la chung ta can no de go khong xoa no di khi ta khong su dung truc tiep
import (
	"database/sql"

	_ "github.com/glebarez/go-sqlite"
	// _ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	// Mo api.db hoac khoi tao neu api.db chua ton tai
	var err error
	DB, err = sql.Open("sqlite", "api.db")

	if err != nil {
		// panic may chu se sap va hien thong bao nhung vi ta co GIN framework nen he thong se khong sap ma hien bao cao
		panic("Could not connect to database.")
	}

	// DB.Ping() Go go cua file database de xem no co phan hoi hay khong. VIec nay dam bao file api.db co the doc/ghi
	// va driver hoat dong binh thuong
	err = DB.Ping()
	if err != nil {
		panic("Could not open to file database.")
	}
	// gioi han toi da so ket noi cung luc la 10
	DB.SetMaxOpenConns(10)
	// Chi dinh so luong ket noi nhan roi nghia la ta chi dinh mo 5 ket noi neu khong co ai su dung ket noi tai
	// thoi diem do, co nghia ta dam bao chung ta luon co it nhat 5 ket noi mo de co the xu li ngay lap tuc no se tang len
	// vi Việc thiết lập một kết nối mới tới Database (Handshake, Auth...) tốn rất nhiều thời gian và CPU.
	// Thay vì đóng kết nối ngay lập tức sau khi xong việc, Go sẽ "giữ lại" một vài kết nối ở trạng thái chờ.
	// toi da la 10 ket noi neu co them yeu cau
	DB.SetMaxIdleConns(5)
	createTables()
}

func createTables() {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	)
	`
	_, err := DB.Exec(createUsersTable)

	if err != nil {
		panic("Could not create users table.")
	}

	// dung dau nhay `` de viet chuoi de co the xuong dong
	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL, 
		dateTime DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN	KEY(user_id) REFERENCES users(id)
	)
	`

	// de chay cau lenh truy van
	_, err = DB.Exec(createEventsTable)
	if err != nil {
		panic("Could not create events table.")
	}
}
