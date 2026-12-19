package service
import(
	"crypto/rand"
	"encoding/hex"
	"time"
)
type Session struct{
	SessionName string `json:"sessionname"`
	ExpireAt time.Time `json:"expireat"`
}
var Sessions = make(map[string]Session)
const Cookie = "session_id"

func GenerateID() (string,error) {
	b := make([]byte,32)
	_,err := rand.Read(b)
	if err != nil {
		return "",err
	}
	return hex.EncodeToString(b),nil
}