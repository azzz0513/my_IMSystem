package bitmap

type Bitmap struct {
	bits []byte
	size int
}

func NewBitmap(size int) *Bitmap {
	if size == 0 {
		size = 250
	}

	return &Bitmap{
		bits: make([]byte, size),
		size: size * 8,
	}
}

// Set 设置id存在
func (b *Bitmap) Set(id string) {
	// id在哪个bit位
	idx := hash(id) % b.size
	// 根据bit位置计算在哪个字节
	byteIdx := idx / 8
	// 在这个字节的第几个bit位
	bitIdx := idx % 8

	b.bits[byteIdx] |= 1 << bitIdx
}

func (b *Bitmap) IsSet(id string) bool {
	idx := hash(id) % b.size
	// 根据bit位置计算在哪个字节
	byteIdx := idx / 8
	// 在这个字节的第几个bit位
	bitIdx := idx % 8

	return (b.bits[byteIdx] & (1 << bitIdx)) != 0
}

func (b *Bitmap) Export() []byte {
	return b.bits
}

func Load(data []byte) *Bitmap {
	if len(data) == 0 {
		return NewBitmap(0)
	}

	return &Bitmap{
		bits: data,
		size: len(data) * 8,
	}
}

func hash(id string) int {
	// 使用BKDR哈希算法
	seed := 121212
	hash := 0
	for _, c := range id {
		hash = hash*seed + int(c)
	}
	return hash & 0x7FFFFFFF
}
