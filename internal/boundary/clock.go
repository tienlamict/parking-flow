// Package boundary chứa các interface ranh giới (Boundary trong mẫu BCE) giữa
// hệ thống và tác nhân bên ngoài ở spec §2.2: thiết bị, cổng thanh toán và
// tác nhân thời gian "Bộ định thời".
package boundary

import (
	"time"

	"parking-flow/internal/entity/chung"
)

// Clock là nguồn thời gian duy nhất của hệ thống.
//
// spec: §2.2 tác nhân "Bộ định thời". Mọi quy tắc có mốc thời gian (QT5, QT9,
// QT12, QT15, UC03) đọc thời gian qua interface này, để test và demo dùng được
// đồng hồ giả thay vì phải chờ thời gian thực.
type Clock interface {
	Now() time.Time
}

// SystemClock là đồng hồ thật, trả về giờ Việt Nam.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().In(chung.GioVietNam) }
