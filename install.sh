#!/usr/bin/bash

set -e

AUTHOR="Nospire"
REPO_NAME="geekcom-clash"
PACKAGE="GeekcomClash"
GITHUB_BASE_URL=${OVERRIDE_GITHUB_BASE_URL:-"https://github.com"}
API_BASE_URL=${OVERRIDE_API_BASE_URL:-"https://api.github.com"}
SCRIPT_URL="${GITHUB_BASE_URL}/${AUTHOR}/${REPO_NAME}/raw/refs/heads/main/install.sh"
BASE_DIR=${OVERRIDE_BASE_DIR:-"${HOME}/homebrew"}
PLUGIN_DIR=${OVERRIDE_PLUGIN_DIR:-"${BASE_DIR}/plugins/${PACKAGE}"}
DATA_DIR=${OVERRIDE_DATA_DIR:-"${BASE_DIR}/data/${PACKAGE}"}
CLEAN_DIRS=(
  "${PLUGIN_DIR}"
  "${DATA_DIR}"
  "${BASE_DIR}/settings/${PACKAGE}"
  "${BASE_DIR}/logs/${PACKAGE}"
)
SUDO="sudo"

# wget без read-таймаута виснет НАМЕРТВО, если CDN (release-assets) застопорится
# на середине файла. Оборачиваем все вызовы: таймаут на соединение/чтение +
# ретраи + докачка. Прозрачно для всех wget ниже по скрипту.
wget() { command wget --timeout=30 --tries=3 --retry-connrefused --continue "$@"; }

# Зеркало (РФ-достижимое) — пробуем ПЕРВЫМ, fallback на GitHub. GitHub раздаёт
# файлы релизов с Fastly (185.199.x), который РФ-провайдеры троттлят в ноль →
# у части РФ-юзеров прямая загрузка душится. Зеркало (gdt.geekcom.org/dl) синкает
# те же ассеты по тем же путям, так что достаточно подменить github.com → зеркало.
MIRROR_BASE="${OVERRIDE_MIRROR_BASE:-https://gdt.geekcom.org/dl}"
fetch() {  # fetch <github_url> <dest>  (без sudo; для root-путей качай в TEMP и mv)
  local url="$1" dest="$2" murl
  if [ -n "$MIRROR_BASE" ]; then
    murl="${url/https:\/\/github.com/$MIRROR_BASE}"
    if [ "$murl" != "$url" ] && command wget -q --timeout=20 --tries=2 -O "$dest" "$murl" 2>/dev/null && [ -s "$dest" ]; then
      return 0
    fi
  fi
  wget -O "$dest" "$url"
}

function usage() {
  echo "Usage: install.sh [options]"
  echo "       curl -L ${SCRIPT_URL} | bash [-s -- [options]]"
  echo
  echo "Options:"
  echo "  -h, --help                  Show this help message and exit"
  echo "  -y, --yes                   Assume yes for all prompts, except specified by args"
  echo "  -v, --version <version>     Specify version"
  echo "      --no-privilege          Run without sudo"
  echo "      --without-plugin        Skip installing ${PACKAGE} plugin"
  echo "      --without-binary        Skip installing Mihomo"
  echo "      --with-geo              Install MetaCubeX geo files (.dat, ~43MB) — по умолчанию НЕ ставятся"
  echo "      --without-geo           (legacy) Skip geo files explicitly"
  echo "      --without-dashboard     Skip installing dashboards"
  echo "      --without-desktop       Skip installing the desktop app (TUI/launcher)"
  echo "      --without-restart       Skip restarting Decky Loader"
  echo "      --clean                 Remove all plugin files (includes config) before installing"
  echo "      --clean-uninstall       Uninstall and remove all plugin files (includes config)"
  echo
  echo "Environment Variables:"
  echo '  OVERRIDE_GITHUB_BASE_URL    Override default: "https://github.com"'
  echo '  OVERRIDE_API_BASE_URL       Override default: "https://api.github.com"'
  echo '  OVERRIDE_BASE_DIR           Override default: "${HOME}/homebrew"'
  echo '  OVERRIDE_PLUGIN_DIR         Override default: "${BASE_DIR}/plugins/${PACKAGE}"'
  echo '  OVERRIDE_DATA_DIR           Override default: "${BASE_DIR}/data/${PACKAGE}"'
  echo
  echo "Examples:"
  echo "  Basic install:   curl -L ${SCRIPT_URL} | bash"
  echo "  Clean install:   curl -L ${SCRIPT_URL} | bash -s -- --clean"
  echo "  Clean uninstall: curl -L ${SCRIPT_URL} | bash -s -- --clean-uninstall"
  echo "  Update blobs:    curl -L ${SCRIPT_URL} | bash -s -- --without-plugin --without-restart"
  echo "  Nightly version: curl -L ${SCRIPT_URL} | bash -s -- --version nightly"
}

function prompt_continue() {
  local bypass_flag=$1
  if [ "$bypass_flag" = "true" ]; then
    echo "Skip this step."
    false
    return
  fi
  if [ "$YES_ALL" = "true" ]; then
    true
    return
  fi

  local response
  read -p "Do you want to continue? [Y/n] " response

  # Convert the response to lowercase
  response=${response,,}

  # Check the response
  if [[ -z "$response" || "$response" == "y" || "$response" == "yes" ]]; then
    true
  elif [[ "$response" == "n" || "$response" == "no" ]]; then
    echo "Skip this step."
    false
  else
    echo "Invalid response. Not continuing."
    false
  fi
}

function clean_all {
  for dir in "${CLEAN_DIRS[@]}"; do
    if [ -d "$dir" ]; then
      echo "Removing $dir ..."
      $SUDO rm -rf "$dir"
    fi
  done
}

while [[ $# -gt 0 ]]; do
  key=$1
  case $key in
    -y|--yes)
      YES_ALL=true
      shift
      ;;
    -v|--version)
      SPECIFIED_VERSION=$2
      shift
      shift
      ;;
    --component)
      COMPONENT_ARG=$2
      shift
      shift
      ;;
    --no-privilege)
      SUDO=""
      shift
      ;;
    --without-plugin)
      WITHOUT_PLUGIN=true
      shift
      ;;
    --without-binary)
      WITHOUT_BINARY=true
      shift
      ;;
    --without-geo)
      WITHOUT_GEO=true
      shift
      ;;
    --with-geo)
      WITH_GEO=true
      shift
      ;;
    --without-dashboard)
      WITHOUT_DASHBOARD=true
      shift
      ;;
    --without-desktop)
      WITHOUT_DESKTOP=true
      shift
      ;;
    --without-restart)
      WITHOUT_RESTART=true
      shift
      ;;
    --clean)
      clean_all
      shift
      ;;
    --clean-uninstall)
      clean_all
      exit 0
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $key"
      echo
      usage
      exit 1
      ;;
  esac
done

if [ "$UID" -eq 0 ]; then
  echo "WARNING: Running as root."
  echo "This may cause permission issues."
  echo "If you insist to continue, please confirm homebrew path below is correct:"
  echo "${BASE_DIR}"
  echo "In most circumstances, this should NOT be: /root/homebrew"
  echo "You SHOULD run sudo with -E flag to preserve environment variables."
  echo
  if ! prompt_continue; then
    exit 1
  fi
fi

TEMP_DIR=$(mktemp -d)

function finish() {
    rm -rf "$TEMP_DIR"
}
trap finish EXIT

REQUIREMENTS=("curl" "unzip" "tar" "gzip")
for req in "${REQUIREMENTS[@]}"; do
  if ! command -v $req &> /dev/null; then
    echo "Error: $req is not installed"
    exit 1
  fi
done

# Channel selection (Release / Nightly). Skipped if --version is given or --yes.
# ВАЖНО: при `curl ... | bash` stdin занят телом скрипта, поэтому read читаем
# из /dev/tty — иначе ввод не считывается и канал молча уходит в Release.
# Если терминала нет (CI/пайп без tty) — пропускаем и берём Release по умолчанию.
if [ -z "${SPECIFIED_VERSION}" ] && [ "$YES_ALL" != "true" ] && [ -e /dev/tty ]; then
  echo
  echo "Install channel / Канал установки:"
  echo "  1) Release — stable (default / по умолчанию)"
  echo "  2) Nightly — latest test build / свежая тестовая сборка"
  read -p "Choose [1/2]: " CHANNEL < /dev/tty || CHANNEL=""
  case "${CHANNEL,,}" in
    2|n|nightly)
      SPECIFIED_VERSION="nightly"
      echo "  -> Nightly"
      ;;
    *)
      echo "  -> Release"
      ;;
  esac
fi

# Component selection. SHARED-CORE: движок+mihomo+юнит всегда в APP_DIR; плагин
# (Game Mode) и GUI (Desktop Mode) — независимые морды поверх. Доустановка одной
# НЕ сносит другую (GUI-морда через позитивный маркер .gui-enabled в deploy-desktop).
APP_DIR="${HOME}/.local/share/geekcom-clash"
INSTALL_PLUGIN_FACE=true             # ставить ли плагин-морду (homebrew/plugins)
DESKTOP_SRC="${PLUGIN_DIR}"          # откуда deploy-desktop берёт бинари
unset GCC_WITH_GUI                   # не задано → deploy-desktop читает маркер (морда как есть)

function set_component() {
  case "$1" in
    plugin)
      echo "  -> Только плагин Decky"
      ;;  # плагин-морда вкл; GUI оставляем как есть (доустановка аддитивна)
    desktop)
      echo "  -> Десктоп-GUI"
      INSTALL_PLUGIN_FACE=false                 # плагин-морду не трогаем (и не сносим)
      DESKTOP_SRC="${TEMP_DIR}/${PACKAGE}"      # бинари из распакованного зипа
      export GCC_WITH_GUI=1
      ;;
    *)
      echo "  -> Всё"
      export GCC_WITH_GUI=1
      ;;
  esac
}

if [ -n "$COMPONENT_ARG" ]; then
  set_component "$COMPONENT_ARG"
elif [ "$YES_ALL" != "true" ] && [ -e /dev/tty ]; then
  echo
  echo "Install components / Что установить:"
  echo "  1) Всё — плагин Decky (Game Mode) + десктоп-GUI (default)"
  echo "  2) Только плагин Decky (Game Mode)"
  echo "  3) Только десктоп-GUI (Desktop Mode)"
  read -p "Choose [1/2/3]: " COMP < /dev/tty || COMP=""
  case "$COMP" in
    2) set_component plugin ;;
    3) set_component desktop ;;
    *) set_component all ;;
  esac
fi

echo "LEGAL NOTICE:"
echo "By confirming installation, you agree to the terms of the software and service license."
echo
if [ -n "${SPECIFIED_VERSION}" ]; then
  echo "Installing $REPO_NAME (${SPECIFIED_VERSION}) ..."
else
  echo "Installing $REPO_NAME ..."
fi
if prompt_continue $WITHOUT_PLUGIN; then
  if [ -z "${SPECIFIED_VERSION}" ]; then
    API_URL="${API_BASE_URL}/repos/${AUTHOR}/${REPO_NAME}/releases/latest"
    RELEASE=$(curl -s "$API_URL")
    MESSAGE=$(echo "${RELEASE}" | grep '"message"' | cut -d '"' -f 4)
    RELEASE_VERSION=$(echo "${RELEASE}" | grep '"tag_name"' | cut -d '"' -f 4)
    RELEASE_URL=$(echo "${RELEASE}" | grep "browser_download_url.*GeekcomClash.zip\"" | cut -d '"' -f 4)

    if [[ "${MESSAGE}" != "" ]]; then
      echo "Github Error: ${MESSAGE}" >&2
      exit 1
    fi
    echo "Version: ${RELEASE_VERSION}"
  else
    RELEASE_URL="${GITHUB_BASE_URL}/${AUTHOR}/${REPO_NAME}/releases/download/${SPECIFIED_VERSION}/${PACKAGE}.zip"
  fi
  if [ -z "${RELEASE_URL}" ]; then
    echo "Failed to get latest release" >&2
    exit 1
  fi

  DL_DEST="${TEMP_DIR}/${PACKAGE}.zip"
  fetch "${RELEASE_URL}" "${DL_DEST}"
  unzip -oq "${DL_DEST}" -d "${TEMP_DIR}"
  if [ "$INSTALL_PLUGIN_FACE" = "true" ]; then
    $SUDO rm -rf "${PLUGIN_DIR}"
    $SUDO mv "${TEMP_DIR}/${PACKAGE}" "${PLUGIN_DIR}"
  fi
  # desktop-only: плагин-морду не ставим, бинари берём из ${TEMP_DIR}/${PACKAGE} (DESKTOP_SRC)
fi

echo "Installing Binaries ..."
if prompt_continue $WITHOUT_BINARY; then
  BIN_DIR="${APP_DIR}"   # SHARED-CORE: mihomo всегда в APP_DIR (user-owned, без sudo)
  mkdir -p "${BIN_DIR}"
	echo "Installing Mihomo ..."

  RELEASE=$(curl -s "${API_BASE_URL}/repos/MetaCubeX/mihomo/releases/latest")
  MESSAGE=$(echo "${RELEASE}" | grep '"message"' | cut -d '"' -f 4)
  RELEASE_VERSION=$(echo "${RELEASE}" | grep '"tag_name"' | cut -d '"' -f 4)
	RELEASE_URL=$(echo "${RELEASE}" | grep "browser_download_url.*mihomo-linux-amd64-${RELEASE_VERSION}.gz\"" | cut -d '"' -f 4);

  if [[ "${MESSAGE}" != "" ]]; then
    echo "Github Error: ${MESSAGE}" >&2
    exit 1
  fi
  if [ -z "${RELEASE_URL}" ]; then
    echo "Failed to get latest release" >&2
    exit 1
  fi
  echo "Version: ${RELEASE_VERSION}"

  DL_DEST="${TEMP_DIR}/mihomo.gz"
  INSTALL_DEST="${BIN_DIR}/mihomo"
  fetch "${RELEASE_URL}" "${DL_DEST}"
	gzip -d "${DL_DEST}"
  rm -f "${INSTALL_DEST}"
  mv "${TEMP_DIR}/mihomo" "${INSTALL_DEST}"
	chmod +x "${INSTALL_DEST}"

  # fail-loud: mihomo обязан быть на месте и не обрезан (≥10МБ), иначе при
  # обрыве загрузки получалась тихая полу-установка без mihomo → VPN не включался.
  sz=$(stat -c%s "${INSTALL_DEST}" 2>/dev/null || echo 0)
  if [ ! -s "${INSTALL_DEST}" ] || [ "${sz}" -lt 10000000 ]; then
    echo "" >&2
    echo "ОШИБКА: mihomo не докачался (${INSTALL_DEST}, ${sz} б). Сеть/троттлинг прервали загрузку. Запустите установку ещё раз." >&2
    exit 1
  fi
fi

# Geo-файлы (MetaCubeX, ~43 МБ) по умолчанию НЕ ставим: наш конфиг маршрутит
# через RULE-SET (ru-domains/ru-geoip/rknasnblock и пр.), а не GEOIP/GEOSITE —
# китайские .dat не нужны. Включить — --with-geo (кастомный конфиг с GEOIP/GEOSITE).
if [ "$WITH_GEO" = "true" ]; then
echo "Installing Geo Files ..."
if prompt_continue $WITHOUT_GEO; then
  $SUDO mkdir -p "${DATA_DIR}"

  echo "Downloading geoip.metadb ..."
  RELEASE_URL="${GITHUB_BASE_URL}/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.metadb"
  DEST="${DATA_DIR}/geoip.metadb"
  $SUDO rm -f "${DEST}"
	fetch "${RELEASE_URL}" "${TEMP_DIR}/geodl" && $SUDO mv "${TEMP_DIR}/geodl" "${DEST}"

  echo "Downloading asn.mmdb ..."
  RELEASE_URL="${GITHUB_BASE_URL}/MetaCubeX/meta-rules-dat/releases/download/latest/GeoLite2-ASN.mmdb"
  DEST="${DATA_DIR}/asn.mmdb"
  $SUDO rm -f "${DEST}"
	fetch "${RELEASE_URL}" "${TEMP_DIR}/geodl" && $SUDO mv "${TEMP_DIR}/geodl" "${DEST}"

  echo "Downloading geoip.dat ..."
  RELEASE_URL="${GITHUB_BASE_URL}/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.dat"
  DEST="${DATA_DIR}/geoip.dat"
  $SUDO rm -f "${DEST}"
	fetch "${RELEASE_URL}" "${TEMP_DIR}/geodl" && $SUDO mv "${TEMP_DIR}/geodl" "${DEST}"

  echo "Downloading geosite.dat ..."
  RELEASE_URL="${GITHUB_BASE_URL}/MetaCubeX/meta-rules-dat/releases/download/latest/geosite.dat"
  DEST="${DATA_DIR}/geosite.dat"
  $SUDO rm -f "${DEST}"
	fetch "${RELEASE_URL}" "${TEMP_DIR}/geodl" && $SUDO mv "${TEMP_DIR}/geodl" "${DEST}"
fi
else
  echo "Geo Files: пропущены (маршрутизация через RULE-SET, китайские .dat не нужны; включить — --with-geo)."
fi

echo "Installing Dashboards ..."
if prompt_continue $WITHOUT_DASHBOARD; then
  DASHBOARD_DIR="${DATA_DIR}/dashboard"
  $SUDO mkdir -p "${DASHBOARD_DIR}"

	echo "Installing yacd..."
  DL_DEST="${TEMP_DIR}/yacd.zip"
  INSTALL_DEST="${DASHBOARD_DIR}/yacd"
	wget -O "${DL_DEST}" ${GITHUB_BASE_URL}/haishanh/yacd/archive/refs/heads/gh-pages.zip
	unzip -oq "${DL_DEST}" -d "${TEMP_DIR}"
  $SUDO rm -rf "${INSTALL_DEST}"
	$SUDO mv "${TEMP_DIR}/yacd-gh-pages" "${INSTALL_DEST}"

	echo "Installing metacubexd..."
  DL_DEST="${TEMP_DIR}/metacubexd.zip"
  INSTALL_DEST="${DASHBOARD_DIR}/metacubexd"
	wget -O "${DL_DEST}" ${GITHUB_BASE_URL}/MetaCubeX/metacubexd/archive/refs/heads/gh-pages.zip
	unzip -oq "${DL_DEST}" -d "${TEMP_DIR}"
  $SUDO rm -rf "${INSTALL_DEST}"
	$SUDO mv "${TEMP_DIR}/metacubexd-gh-pages" "${INSTALL_DEST}"

	echo "Installing zashboard..."
  DL_DEST="${TEMP_DIR}/zashboard.zip"
  INSTALL_DEST="${DASHBOARD_DIR}/zashboard"
	wget -O "${DL_DEST}" ${GITHUB_BASE_URL}/Zephyruso/zashboard/releases/latest/download/dist-cdn-fonts.zip
	unzip -oq "${DL_DEST}" -d "${TEMP_DIR}"
  $SUDO rm -rf "${INSTALL_DEST}"
	$SUDO mv "${TEMP_DIR}/dist" "${INSTALL_DEST}"
fi

echo "Installing Desktop App ..."
if prompt_continue $WITHOUT_DESKTOP; then
  DEPLOY="${DESKTOP_SRC}/desktop/deploy-desktop.sh"
  if [ -f "$DEPLOY" ]; then
    VER=$(grep '"version"' "${DESKTOP_SRC}/package.json" 2>/dev/null | head -1 | cut -d'"' -f4)
    # GCC_WITH_GUI наследуется из export (для all/desktop=1; для plugin не задан →
    # deploy-desktop читает маркер .gui-enabled и сохраняет текущее состояние GUI).
    GCC_USER="$(id -un)" GCC_PLUGIN_DIR="${DESKTOP_SRC}" GCC_VERSION="${VER}" \
      bash "$DEPLOY" || echo "  desktop deploy failed (non-fatal)"
    if [ -f "${APP_DIR}/geekcom-clash-gui-launch" ]; then
      echo "  Готово: десктоп-GUI — ярлык «Geekcom Clash» на рабочем столе и в меню."
    else
      echo "  Готово: движок развёрнут (без десктоп-GUI)."
    fi
  else
    echo "  (desktop files not in this build, skipping)"
  fi
fi

echo "Installation complete."
echo
# Рестарт Decky нужен только если ставили/обновляли плагин-морду (Game Mode).
# Для «только GUI» (desktop) плагин не трогали → Decky дёргать незачем.
if [ "$INSTALL_PLUGIN_FACE" = "true" ]; then
  echo "Restarting Decky Loader ..."
  if prompt_continue $WITHOUT_RESTART; then
    $SUDO systemctl restart plugin_loader.service
  fi
fi
