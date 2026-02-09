package saga

type SagaData map[string]any

func (s SagaData) Set(key string, value any) {
	s[key] = value
}

func (s SagaData) Get(key string) (any, bool) {
	val, exists := s[key]
	return val, exists
}

func (s SagaData) GetString(key string) (string, bool) {
	val, exists := s[key]
	if !exists {
		return "", false
	}
	str, ok := val.(string)
	return str, ok
}
