<div align="center">
  <img src="./assets/logo.png" width="120" alt="Geekcom Clash">

  # Geekcom Clash

  **VPN для Steam Deck на ядре Mihomo.**
  Панель в игровом режиме и окно на рабочем столе.
</div>

![Geekcom Clash на рабочем столе](./assets/window.png)

## Возможности

- Плагин и окно работают вместе: подписки, сервер и маршруты у них общие
- VPN для всей системы: игры, обновления SteamOS, Flathub, Decky
- Маршруты: **Правила**, **Всё через VPN**, **Напрямую**
- Несколько подписок, у каждой свой список серверов
- Подписку можно добавить с телефона
- Русский и английский язык
- Установка и обновление одной командой

## Установка

> Требуется [Decky Loader](https://decky.xyz/). Перейди в режим рабочего стола, открой терминал:

```bash
curl -L https://gdt.geekcom.org/clash | bash
```

## Как пользоваться

### 🎮 Игровой режим (плагин Decky)

![Инструкция: игровой режим](./docs/usage-gaming.png)

### 🖥️ Рабочий стол

![Инструкция: рабочий стол](./docs/usage-desktop.png)

После самого первого включения дайте VPN около минуты: он скачивает списки сайтов
для режима «Правила». Дальше они хранятся на Деке.

### Полезные команды

```bash
# чистая переустановка (сбросить конфиг)
curl -L https://gdt.geekcom.org/clash | bash -s -- --clean

# полное удаление
curl -L https://gdt.geekcom.org/clash | bash -s -- --clean-uninstall
```

## Сообщество

- 📣 Канал: [Steam Deck Games](https://t.me/geekcom_deck_games)
- 📰 Новости: [Steam Deck GeekCom](https://t.me/geekcomdeck_news)
- 💬 Чат: [Geekcom-HUB](https://t.me/Geekcom_hub)
- ❤️ Поддержать / подписка: [Boosty](https://boosty.to/steamdecks)

## Сборка из исходников

```bash
pnpm install
pnpm build   # → dist/index.js
```

Бэкенд: Python (`main.py` + `py_modules/`), панель: React/TS (`src/`) на `@decky/ui`,
движок и окно: Go (`desktop/`).

## Происхождение и лицензия

Форк [chenx-dust/DeckyClash](https://github.com/chenx-dust/DeckyClash).
Ядро: [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo).
Шрифт: [Nunito](https://github.com/googlefonts/nunito), SIL Open Font License.

Лицензия: **BSD-3-Clause** (см. [LICENSE](./LICENSE)).
