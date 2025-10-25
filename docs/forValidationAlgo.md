Отличный вопрос! Один из ключевых вызовов проекта `lem-in` — это **валидность входных данных**. Программа должна строго проверять структуру данных и корректность формата, чтобы избежать некорректного поведения при построении карты или симуляции движения муравьёв.

---

## ⚠️ Возможные ошибки, которые необходимо проверять:

### 🧱 **Ошибки в комнатах (Rooms):**

1. **Повторяющиеся имена комнат**

   * 🚫 Нельзя: `A 1 2`, `A 5 6`
   * ✅ Решение: использовать `map[string]bool` или проверку в `parsedData.Rooms` при парсинге.

2. **Повторяющиеся координаты**

   * 🚫 Нельзя: `A 1 2`, `B 1 2`
   * ✅ Решение: хранить координаты в `map[string]string` с ключом вида `fmt.Sprintf("%d:%d", x, y)`

3. **Имя комнаты начинается с `L` или `#`**

   * 🚫 Пример: `L1 2 3`, `#badroom 3 5`
   * ✅ Решение: проверка перед добавлением

4. **Неправильный формат комнаты**

   * 🚫 Пример: `A 1`, `A one two`, `A1 1 2 3`
   * ✅ Решение: проверка на `len(parts) == 3` и `strconv.Atoi()`

---

### 🌉 **Ошибки в туннелях (Tunnels):**

1. **Повторяющийся туннель**

   * 🚫 Нельзя: `A-B`, `B-A` (один туннель дважды)
   * ✅ Решение: сортировать `A-B` → `A-B` и проверять наличие в `map[string]bool`

2. **Туннель к несуществующей комнате**

   * 🚫 Пример: `A-Z` (если `Z` не определена как комната)
   * ✅ Решение: проверять, что обе комнаты присутствуют в `parsedData.Rooms`

3. **Связь комнаты самой с собой**

   * 🚫 Пример: `A-A`
   * ✅ Проверка `from == to`

4. **Неверный формат**

   * 🚫 Пример: `A--B`, `A/B`, `A B`
   * ✅ Проверка: `strings.Count(line, "-") == 1`

---

## ✅ Рекомендации по валидации данных:

```go
func isRoomNameValid(name string) bool {
	return !strings.HasPrefix(name, "L") && !strings.HasPrefix(name, "#") && !strings.Contains(name, " ")
}
```

```go
func validateRoomUniqueness(roomName string, coordsKey string, nameSet map[string]bool, coordsSet map[string]bool) error {
	if nameSet[roomName] {
		return fmt.Errorf("ERROR: duplicate room name %s", roomName)
	}
	if coordsSet[coordsKey] {
		return fmt.Errorf("ERROR: duplicate room coordinates for %s", roomName)
	}
	nameSet[roomName] = true
	coordsSet[coordsKey] = true
	return nil
}
```

```go
func isTunnelValid(from, to string, roomMap map[string]*Room, existingTunnels map[string]bool) error {
	if from == to {
		return fmt.Errorf("ERROR: tunnel connects room to itself: %s-%s", from, to)
	}
	if _, ok := roomMap[from]; !ok {
		return fmt.Errorf("ERROR: unknown room in tunnel: %s", from)
	}
	if _, ok := roomMap[to]; !ok {
		return fmt.Errorf("ERROR: unknown room in tunnel: %s", to)
	}
	key := from + "-" + to
	reverseKey := to + "-" + from
	if existingTunnels[key] || existingTunnels[reverseKey] {
		return fmt.Errorf("ERROR: duplicate tunnel between %s and %s", from, to)
	}
	existingTunnels[key] = true
	return nil
}
```

---

### ❗Важно

Если данные неверные — **выводим `ERROR: invalid data format`**, чтобы соответствовать условиям проекта. Можно конкретизировать ошибку по желанию.

---

Хочешь, я помогу внедрить эти проверки в твой текущий код парсера?
