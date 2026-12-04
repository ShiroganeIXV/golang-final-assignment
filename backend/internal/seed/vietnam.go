package seed

var familyNames = []string{
	"Nguyễn", "Trần", "Lê", "Phạm", "Hoàng", "Huỳnh", "Phan", "Vũ", "Võ", "Đặng",
	"Bùi", "Đỗ", "Hồ", "Ngô", "Dương", "Lý", "Đinh", "Trương", "Lâm", "Mai",
}

var familyWeights = []int{38, 11, 9, 7, 5, 4, 4, 4, 3, 2, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1}

var maleMiddle = []string{"Văn", "Đức", "Minh", "Quốc", "Hữu", "Thành", "Gia", "Anh", "Hoàng", "Công", "Tuấn", "Xuân"}
var femaleMiddle = []string{"Thị", "Ngọc", "Thu", "Thanh", "Minh", "Phương", "Khánh", "Bảo", "Hồng", "Mai", "Diệu", "Kim"}

var maleGiven = []string{
	"Anh", "Bảo", "Bình", "Cường", "Dũng", "Duy", "Đạt", "Hải", "Hiếu", "Hoàng", "Hùng", "Huy",
	"Khang", "Khoa", "Kiên", "Long", "Lộc", "Luân", "Minh", "Nam", "Nghĩa", "Nhân", "Phát", "Phong",
	"Phúc", "Quang", "Quân", "Sơn", "Tài", "Thắng", "Thịnh", "Toàn", "Trí", "Trung", "Tuấn", "Việt", "Vinh", "Vũ",
}

var femaleGiven = []string{
	"An", "Anh", "Châu", "Chi", "Dung", "Giang", "Hà", "Hạnh", "Hằng", "Hiền", "Hoa", "Hương",
	"Huyền", "Lan", "Linh", "Loan", "Ly", "Mai", "My", "Nga", "Ngân", "Ngọc", "Nhi", "Nhung",
	"Oanh", "Phương", "Quyên", "Tâm", "Thảo", "Thư", "Trang", "Trâm", "Uyên", "Vân", "Vy", "Yến",
}

type province struct {
	name      string
	districts []string
	streets   []string
}

var provinces = []province{
	{"TP. Hồ Chí Minh", []string{"Quận 1", "Quận 3", "Quận 5", "Quận 7", "Quận 10", "Quận Bình Thạnh", "Quận Phú Nhuận", "Quận Gò Vấp", "Quận Tân Bình", "TP. Thủ Đức"},
		[]string{"Nguyễn Thị Minh Khai", "Lê Văn Sỹ", "Cách Mạng Tháng Tám", "Điện Biên Phủ", "Nguyễn Văn Trỗi", "Phan Xích Long", "Nguyễn Oanh", "Võ Văn Ngân", "Huỳnh Tấn Phát", "Hai Bà Trưng"}},
	{"Hà Nội", []string{"Quận Ba Đình", "Quận Hoàn Kiếm", "Quận Đống Đa", "Quận Cầu Giấy", "Quận Thanh Xuân", "Quận Hai Bà Trưng", "Quận Hoàng Mai", "Quận Long Biên", "Quận Nam Từ Liêm", "Quận Tây Hồ"},
		[]string{"Kim Mã", "Hàng Bài", "Xã Đàn", "Xuân Thủy", "Nguyễn Trãi", "Bạch Mai", "Giải Phóng", "Nguyễn Văn Cừ", "Mỹ Đình", "Lạc Long Quân"}},
	{"Đà Nẵng", []string{"Quận Hải Châu", "Quận Thanh Khê", "Quận Sơn Trà", "Quận Ngũ Hành Sơn", "Quận Liên Chiểu"},
		[]string{"Lê Duẩn", "Nguyễn Văn Linh", "Điện Biên Phủ", "Võ Nguyên Giáp", "Ngô Quyền", "Tôn Đức Thắng"}},
	{"Hải Phòng", []string{"Quận Lê Chân", "Quận Ngô Quyền", "Quận Hồng Bàng", "Quận Kiến An"},
		[]string{"Lạch Tray", "Tô Hiệu", "Văn Cao", "Lê Lợi", "Trần Nguyên Hãn"}},
	{"Cần Thơ", []string{"Quận Ninh Kiều", "Quận Cái Răng", "Quận Bình Thủy"},
		[]string{"30 Tháng 4", "Mậu Thân", "Trần Hưng Đạo", "Nguyễn Văn Cừ", "Hùng Vương"}},
	{"Bình Dương", []string{"TP. Thủ Dầu Một", "TP. Dĩ An", "TP. Thuận An"},
		[]string{"Đại lộ Bình Dương", "Yersin", "Phú Lợi", "Nguyễn An Ninh"}},
	{"Đồng Nai", []string{"TP. Biên Hòa", "TP. Long Khánh", "Huyện Nhơn Trạch"},
		[]string{"Phạm Văn Thuận", "Đồng Khởi", "Võ Thị Sáu", "Nguyễn Ái Quốc"}},
	{"Khánh Hòa", []string{"TP. Nha Trang", "TP. Cam Ranh"},
		[]string{"Trần Phú", "Thống Nhất", "Lê Thánh Tôn", "23 Tháng 10"}},
	{"Thừa Thiên Huế", []string{"TP. Huế"},
		[]string{"Lê Lợi", "Hùng Vương", "Nguyễn Huệ", "Bà Triệu"}},
	{"Nghệ An", []string{"TP. Vinh", "Thị xã Cửa Lò"},
		[]string{"Quang Trung", "Lê Hồng Phong", "Nguyễn Văn Cừ", "Trường Thi"}},
	{"Quảng Ninh", []string{"TP. Hạ Long", "TP. Cẩm Phả", "TP. Uông Bí"},
		[]string{"Hạ Long", "Trần Hưng Đạo", "Lê Thánh Tông", "Cái Dăm"}},
	{"Lâm Đồng", []string{"TP. Đà Lạt", "TP. Bảo Lộc"},
		[]string{"Phan Đình Phùng", "Trần Phú", "Bùi Thị Xuân", "Hai Bà Trưng"}},
}

var provinceWeights = []int{30, 24, 8, 5, 5, 6, 5, 4, 3, 4, 3, 3}

var phonePrefixes = []string{"090", "091", "093", "094", "096", "097", "098", "086", "088", "089", "070", "077", "079", "083", "084", "085", "032", "033", "034", "035", "036", "037", "038", "039"}

var reviewTexts = map[int][]string{
	5: {
		"Một trong những cuốn hay nhất mình từng đọc, đọc một mạch không dứt ra được.",
		"Cốt truyện cuốn hút, nhân vật được xây dựng rất có chiều sâu. Rất đáng mua.",
		"Sách giao nhanh, bìa đẹp, nội dung xuất sắc. Sẽ giới thiệu cho bạn bè.",
		"Đọc xong vẫn còn nghĩ mãi về cái kết. Năm sao không chút do dự.",
		"Văn phong cuốn hút, nhịp truyện vừa phải, càng đọc càng thấm.",
		"Mua tặng em gái mà mình đọc trước luôn, quá hay.",
		"Đây là lần thứ hai mình đọc lại và vẫn thấy cảm động như lần đầu.",
		"Giấy tốt, chữ in rõ, đóng gói cẩn thận. Nội dung thì khỏi bàn.",
	},
	4: {
		"Sách hay, có vài đoạn hơi dài nhưng tổng thể rất đáng đọc.",
		"Nội dung tốt, phần giữa hơi chậm nhưng cái kết bù lại tất cả.",
		"Đọc khá cuốn, nhân vật chính dễ đồng cảm. Đóng gói ổn.",
		"Mình thích cách tác giả kể chuyện, chỉ tiếc phần kết hơi vội.",
		"Sách đẹp, giao đúng hẹn. Nội dung hay hơn mình mong đợi.",
		"Đáng tiền, phù hợp để đọc thư giãn cuối tuần.",
	},
	3: {
		"Đọc được, không quá xuất sắc như lời giới thiệu.",
		"Mở đầu hấp dẫn nhưng càng về sau càng đuối.",
		"Nội dung ổn, hợp với ai thích thể loại này.",
		"Bìa đẹp nhưng nội dung chỉ ở mức trung bình.",
		"Có vài ý hay nhưng cách triển khai còn dài dòng.",
	},
	2: {
		"Mình hơi thất vọng, cốt truyện khá dễ đoán.",
		"Nhịp truyện chậm, nhiều đoạn lan man, đọc khá mệt.",
		"Không hợp gu mình lắm, nhân vật thiếu chiều sâu.",
	},
	1: {
		"Không như kỳ vọng, đọc được nửa cuốn thì bỏ.",
		"Nội dung rời rạc, khó theo dõi. Không khuyến khích mua.",
	},
}

var orderNotes = []string{
	"", "", "", "", "", "",
	"Giao giờ hành chính giúp mình.",
	"Gọi trước khi giao 15 phút.",
	"Gói quà giúp mình, sách để tặng.",
	"Giao ngoài giờ hành chính, sau 18h.",
	"Để ở bảo vệ tòa nhà nếu không có người nhận.",
	"Bọc chống sốc giúp mình, cảm ơn shop.",
}
