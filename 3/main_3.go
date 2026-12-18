package main

type StringIntMap struct {
	data map[string]int
}

func main() {
	// Для проверки запустите тесты
}

func (m *StringIntMap) Add(key string, value int) {
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	delete(m.data, key)
}

func (m *StringIntMap) Copy() map[string]int {
	mapCopy := make(map[string]int, len(m.data))

	for i, v := range m.data {
		mapCopy[i] = v
	}

	return mapCopy
}

func (m *StringIntMap) Exists(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *StringIntMap) Get(key string) (int, bool) {

	v, exists := m.data[key]
	if !exists {
		return 0, false
	}

	return v, true
}
