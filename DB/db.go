package db

// File này quản lý kết nối cơ sở dữ liệu SQLite và khởi tạo các bảng cần thiết.
// Copilot-generated
// khoi tao co so du lieu
// dau _ de Go biet la chung ta can no de go khong xoa no di khi ta khong su dung truc tiep
import (
	"database/sql"

	_ "github.com/glebarez/go-sqlite"
	// _ "github.com/mattn/go-sqlite3"
)

// tai sao lai khoi tao db o day ma khong khoi tao trong main.go? Vi neu khoi tao trong main.go thi no se bi khoi tao lai moi lan co request den, dieu nay khong can thiet va lam giam hieu nang cua ung dung. Vi khi khoi tao db o day thi no chi duoc khoi tao 1 lan duy nhat khi ung dung duoc chay, va sau do no se duoc su dung lai cho tat ca cac request den ma khong can phai khoi tao lai.	
// Vidu cu the khi co request den, no se su dung db da duoc khoi tao o day de thuc hien cac thao tac truy van ma khong can phai khoi tao lai db moi lan co request den, dieu nay giup nang cao hieu nang va tiet kiem tai nguyen cua ung dung.

var DB *sql.DB
// ham initDB nay moi lan co resquest đến là nó bị gọi nhiều lần đúng không? Không, hàm InitDB chỉ được gọi một lần duy nhất khi ứng dụng khởi động. Khi bạn gọi db.InitDB() trong main.go, nó sẽ thiết lập kết nối đến cơ sở dữ liệu và tạo các bảng nếu chúng chưa tồn tại. Sau đó, biến DB sẽ chứa kết nối đến cơ sở dữ liệu và có thể được sử dụng trong toàn bộ ứng dụng để thực hiện các truy vấn mà không cần phải khởi tạo lại kết nối mỗi lần có request đến.
// con truong hop de bien db trong initDB thi sao // Nếu bạn muốn sử dụng biến DB trong hàm InitDB, bạn cần đảm bảo rằng biến DB đã được khai báo ở cấp độ package (như trong đoạn mã trên) và sau đó gán giá trị cho nó trong hàm InitDB. Ví dụ:
// var DB *sql.DB
// func InitDB() {
//     var err error
//     DB, err = sql.Open("sqlite", "api.db")
//     if err != nil {
//         panic("Could not connect to database.")
//     }
//     // ... rest of the code ...
// }
// vi sao phai khai bao biến db ở cấp độ package? Việc khai báo biến DB ở cấp độ package cho phép nó được truy cập từ bất kỳ file nào trong cùng package mà không cần phải truyền nó qua các hàm hoặc cấu trúc. Điều này giúp đơn giản hóa việc sử dụng kết nối cơ sở dữ liệu trong toàn bộ ứng dụng, vì bạn có thể trực tiếp sử dụng biến DB để thực hiện các truy vấn mà không cần phải lo lắng về việc truyền kết nối qua lại giữa các hàm hoặc cấu trúc.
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

	createRegistrationsTable := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		event_id INTEGER,
		FOREIGN KEY(user_id) REFERENCES users(id),
		FOREIGN KEY(event_id) REFERENCES events(id)
	)
`
	_, err = DB.Exec(createRegistrationsTable)
	if err != nil {
		panic("Could not create registrations table.")
	}
}
