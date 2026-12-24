#!/usr/bin/bash
# Деплой/обновление десктоп-набора Geekcom Clash — NIGHTLY (Go-движок + Fyne-GUI).
# Идемпотентен. Зовётся из двух мест (одна логика — нет рассинхрона):
#   1) плагин при загрузке (main.py _deploy_desktop) — как root, для GCC_USER;
#   2) install.sh / вручную с рабочего стола.
#
# Параметры через env:
#   GCC_USER       — целевой пользователь (по умолчанию текущий)
#   GCC_PLUGIN_DIR — каталог с бинарями (desktop/), по умолч. ~/homebrew/plugins/GeekcomClash
#   GCC_VERSION    — версия (пишется в стамп, чтобы плагин не редеплоил каждый раз)
#   GCC_WITH_GUI   — 1/0: ставить ли Fyne-GUI + ярлык (морда Desktop Mode). Без env
#                    читаем позитивный маркер .gui-enabled (есть → 1, нет → 0).
#                    SHARED-CORE: mihomo+движок+юнит всегда в APP_DIR; плагин и GUI —
#                    независимые морды, доустановка одной не сносит другую.
set -e
export PATH="/usr/sbin:/usr/bin:/sbin:/bin:${PATH}"

TARGET_USER="${GCC_USER:-$(id -un)}"
TARGET_HOME=$(getent passwd "$TARGET_USER" | cut -d: -f6)
PLUGIN_DIR="${GCC_PLUGIN_DIR:-$TARGET_HOME/homebrew/plugins/GeekcomClash}"
SRC="$PLUGIN_DIR/desktop"
APP_DIR="$TARGET_HOME/.local/share/geekcom-clash"
BIN_MIHOMO="$APP_DIR/mihomo"   # SHARED-CORE: mihomo всегда в APP_DIR (общий для плагина и GUI)
SETTINGS_DIR="$TARGET_HOME/homebrew/settings/GeekcomClash"   # config.json (regen читает)
DATA_DIR="$TARGET_HOME/homebrew/data/GeekcomClash"           # running_config + mihomo -d
DASH_DIR="$DATA_DIR/dashboard"                               # external-ui
VERSION="${GCC_VERSION:-unknown}"

[ -d "$SRC" ] || { echo "deploy-desktop: no $SRC, skip"; exit 0; }
[ -f "$SRC/geekcom-clash" ] || { echo "deploy-desktop: no engine binary in $SRC, skip"; exit 0; }

asuser() { if [ "$(id -un)" = "$TARGET_USER" ]; then "$@"; else runuser -u "$TARGET_USER" -- "$@"; fi; }
asroot() { if [ "$(id -u)" -eq 0 ]; then "$@"; else sudo "$@"; fi; }

asuser mkdir -p "$APP_DIR" "$TARGET_HOME/.local/share/applications" "$TARGET_HOME/Desktop"

# --- The one core everybody runs. The release brings a tested one; plugin 2.0 kept
# its updates in plugin/bin, where the service never saw them. Take whichever is
# newer than the core in place, never an older one. ---
ver() { "$1" -v 2>/dev/null | grep -oE 'v[0-9]+(\.[0-9]+)+' | head -1; }
for NEW in "$SRC/mihomo" "$PLUGIN_DIR/bin/mihomo"; do
  [ -f "$NEW" ] || continue
  asroot chmod +x "$NEW"   # Decky unpacks without the executable bit
  HAVE=$(ver "$BIN_MIHOMO" || true)
  if [ "$(printf '%s\n%s\n' "$HAVE" "$(ver "$NEW")" | sort -V | tail -1)" != "$HAVE" ]; then
    asuser cp -f "$NEW" "$BIN_MIHOMO.new"
    asuser chmod +x "$BIN_MIHOMO.new"
    asuser mv -f "$BIN_MIHOMO.new" "$BIN_MIHOMO"
    echo "deploy-desktop: mihomo $(ver "$BIN_MIHOMO")"
  fi
  asroot rm -f "$NEW"
done
[ -f "$BIN_MIHOMO" ] || { echo "deploy-desktop: no mihomo in this build"; exit 1; }

# --- чистка хлама эпохи TUI (v1.x): старый Bubble Tea TUI, ctl, python-shim ---
asuser rm -rf "$APP_DIR/geekcom-clash-tui" "$APP_DIR/geekcom-clash-ctl" \
  "$APP_DIR/decky_shim.py" "$APP_DIR/__pycache__" 2>/dev/null || true

# --- GUI: в v2 десктоп-морда включена ПО УМОЛЧАНИЮ (ключевая фича 2.0). Явный
# GCC_WITH_GUI=0 выключает и персистит негативный маркер .gui-disabled (переживает
# авто-деплой плагина). Ярлык в Game Mode безвреден — его там не видно. ---
MARKER_OFF="$APP_DIR/.gui-disabled"
if [ -n "$GCC_WITH_GUI" ]; then
  WITH_GUI="$GCC_WITH_GUI"
  if [ "$WITH_GUI" = "1" ]; then asuser rm -f "$MARKER_OFF"; else asuser touch "$MARKER_OFF"; fi
elif [ -f "$MARKER_OFF" ]; then
  WITH_GUI=0
else
  WITH_GUI=1
fi

# --- движок + логотип (ВСЕГДА — нужны и плагину, и GUI) ---
asuser cp -f "$SRC/geekcom-clash" "$SRC/logo.png" "$APP_DIR/"
asuser chmod +x "$APP_DIR/geekcom-clash"

# --- Fyne-GUI + лаунчер + ярлык (только если WITH_GUI=1) ---
if [ "$WITH_GUI" = "1" ] && [ -f "$SRC/geekcom-clash-gui" ]; then
  asuser cp -f "$SRC/geekcom-clash-gui" "$APP_DIR/"
  asuser chmod +x "$APP_DIR/geekcom-clash-gui"

  LAUNCH="$APP_DIR/geekcom-clash-gui-launch"
  printf '#!/usr/bin/bash\nexport GEEKCOM_CLASH_DIR=%q\nexport GEEKCOM_CLASH_MIHOMO=%q\nexport GEEKCOM_CLASH_RESOURCE_DIR=%q\nexec %q "$@"\n' \
    "$SETTINGS_DIR" "$BIN_MIHOMO" "$DATA_DIR" "$APP_DIR/geekcom-clash-gui" | asuser tee "$LAUNCH" >/dev/null
  asuser chmod +x "$LAUNCH"

  DESKTOP="[Desktop Entry]
Type=Application
Name=Geekcom Clash
GenericName=VPN
Comment=Geekcom Clash VPN
Icon=$APP_DIR/logo.png
Exec=$LAUNCH
Terminal=false
Categories=Network;System;"
  printf '%s\n' "$DESKTOP" | asuser tee "$TARGET_HOME/.local/share/applications/geekcom-clash.desktop" >/dev/null
  printf '%s\n' "$DESKTOP" | asuser tee "$TARGET_HOME/Desktop/geekcom-clash.desktop" >/dev/null
  asuser chmod +x "$TARGET_HOME/.local/share/applications/geekcom-clash.desktop" "$TARGET_HOME/Desktop/geekcom-clash.desktop"
else
  # GUI выключен (только плагин) — убираем приложение/ярлык от прошлых установок
  asuser rm -f "$APP_DIR/geekcom-clash-gui" "$APP_DIR/geekcom-clash-gui-launch" \
    "$TARGET_HOME/.local/share/applications/geekcom-clash.desktop" \
    "$TARGET_HOME/Desktop/geekcom-clash.desktop"
fi

# --- systemd --user юнит (ExecStartPre = ЭТОТ Go-движок regen, единый источник) ---
asuser env GEEKCOM_CLASH_DIR="$SETTINGS_DIR" GEEKCOM_CLASH_MIHOMO="$BIN_MIHOMO" \
  GEEKCOM_CLASH_RESOURCE_DIR="$DATA_DIR" GEEKCOM_CLASH_DASHBOARD_DIR="$DASH_DIR" \
  "$APP_DIR/geekcom-clash" install-unit || true

# --- setcap + sudoers-самохил (после апдейта mihomo cap слетает) ---
SETCAP=$(command -v setcap || echo /usr/bin/setcap)
asroot "$SETCAP" 'cap_net_admin,cap_net_raw=+ep' "$BIN_MIHOMO" || true
WRAP="$APP_DIR/geekcom-setcap"
printf '#!/usr/bin/bash\nexec "%s" "cap_net_admin,cap_net_raw=+ep" "%s"\n' "$SETCAP" "$BIN_MIHOMO" | asuser tee "$WRAP" >/dev/null
asuser chmod +x "$WRAP"
TMP=$(mktemp)
printf '%s ALL=(root) NOPASSWD: %s\n' "$TARGET_USER" "$WRAP" > "$TMP"
if asroot visudo -cf "$TMP" >/dev/null 2>&1; then
  # zz- чтобы сортировалось ПОСЛЕ /etc/sudoers.d/wheel (иначе %wheel с паролем перебивает)
  asroot install -m 0440 -o root -g root "$TMP" /etc/sudoers.d/zz-geekcom-clash
  asroot rm -f /etc/sudoers.d/geekcom-clash
fi
rm -f "$TMP"

# --- polkit (resolved без окна пароля) ---
[ -f "$SRC/49-geekcom-clash.rules" ] && asroot install -m 0644 "$SRC/49-geekcom-clash.rules" /etc/polkit-1/rules.d/49-geekcom-clash.rules || true

# --- права: дек-юзер должен писать настройки/конфиг ---
asroot chown -R "$TARGET_USER:$TARGET_USER" "$SETTINGS_DIR" "$DATA_DIR" 2>/dev/null || true

# --- стамп версии ---
printf '%s\n' "$VERSION" | asuser tee "$APP_DIR/.deployed-version" >/dev/null
echo "deploy-desktop: ok for $TARGET_USER ($VERSION, gui=$WITH_GUI)"
