# ASUS NumberPad

Userspace-демон для Linux: тачпад ноутбука ASUS с подсвеченным цифровым блоком
(NumberPad) работает как numpad. Один статический бинарь, без Python.

Сейчас поддерживается раскладка **m433ia** (VivoBook с `%` и `=`).

Ядро Linux NumberPad в тачпад не встраивает. Демон читает evdev, шлёт клавиши
через uinput и включает подсветку HID-командой на i2c `0x15`.

## Жесты

| Жест | Где | Действие |
| --- | --- | --- |
| Удержание ~0.5 с | Правый верхний угол (иконка NumLock) | Включить / выключить numpad |
| Короткий тап | Левый верхний угол, тачпад | `KEY_CALC` (калькулятор) |
| Короткий тап | Левый верхний угол, numpad | Цикл яркости: low → half → full |
| Касание ячейки | Сетка, только numpad | Клавиша раскладки |

Короткий тап по NumLock игнорируется. Свайп из угла калькулятор не запускает.
Подсветка и режим меняются только после успешной записи на i2c. `KEY_NUMLOCK`
в систему не отправляется — иначе рассинхронизируется LED клавиатуры.

После выключения numpad курсору иногда нужен один короткий тап, чтобы libinput
сбросил залипшее касание.

## Конфликт со старым Python-драйвером

Если установлен `asus_touchpad_numpad.service`, его нужно остановить — оба
захватывают тачпад:

```bash
sudo systemctl stop asus_touchpad_numpad.service
sudo systemctl disable asus_touchpad_numpad.service
```

## Требования

- Linux, Go 1.22+
- Модули `uinput`, `i2c-dev`
- Права на `/dev/input/event*`, `/dev/uinput`, `/dev/i2c-*` (обычно root)

## Сборка

```bash
go test ./...
make
```

## Запуск

```bash
sudo ./asus-numpad -v
```

Ctrl+C гасит подсветку и отпускает тачпад.

Флаги:

- `-layout m433ia` — раскладка
- `-hold 500ms` — время удержания NumLock
- `-v` — подробный лог

## systemd

```bash
sudo make install
sudo systemctl enable --now asus-numpad.service
```

Снять:

```bash
sudo make uninstall
```
