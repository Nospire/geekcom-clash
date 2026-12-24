import os
import pwd
import subprocess
from typing import Awaitable, Callable, Optional, List

import decky
from decky import logger

# The core and the engine live in the user's home: the plugin, the desktop window
# and the service all run these files, and an update here reaches all three.
CORE_DIR = os.path.join(decky.DECKY_USER_HOME, ".local", "share", "geekcom-clash")

ExitCallback = Callable[[Optional[int]], Awaitable[None]]

# Единая служба для плагина (игровой режим) и desktop-TUI: один mihomo под
# systemd --user юнитом geekcom-clash.service. Плагин работает как root, юнит
# принадлежит пользователю (DECKY_USER) → управляем через runuser + чистый env
# (Decky инжектит LD_LIBRARY_PATH, ломающий системные бинари).
UNIT = "geekcom-clash.service"


def _target_user() -> str:
    return os.environ.get("DECKY_USER", "deck")


def clean_env(user: str) -> dict:
    env = {k: v for k, v in os.environ.items()
           if k not in ("LD_LIBRARY_PATH", "LD_PRELOAD")}
    env["PATH"] = "/usr/sbin:/usr/bin:/sbin:/bin"
    try:
        uid = pwd.getpwnam(user).pw_uid
    except KeyError:
        uid = 1000
    env["XDG_RUNTIME_DIR"] = f"/run/user/{uid}"
    return env


def _systemctl_user(*args: str, timeout: Optional[float] = 30) -> subprocess.CompletedProcess:
    """systemctl --user <args> для целевого пользователя."""
    user = _target_user()
    env = clean_env(user)
    if os.geteuid() == 0:
        cmd = ["runuser", "-u", user, "--", "systemctl", "--user", *args]
    else:
        cmd = ["systemctl", "--user", *args]
    return subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=timeout)


class CoreController:
    BIN_NAME = "mihomo"
    CORE_PATH = os.path.join(CORE_DIR, BIN_NAME)
    CONFIG_PATH = os.path.join(decky.DECKY_PLUGIN_RUNTIME_DIR, "running_config.yaml")
    RESOURCE_DIR = decky.DECKY_PLUGIN_RUNTIME_DIR

    def __init__(self):
        self._exit_callback: Optional[ExitCallback] = None

    @property
    def is_running(self) -> bool:
        try:
            r = _systemctl_user("is-active", UNIT, timeout=10)
            return r.stdout.strip() == "active"
        except Exception as e:
            logger.error(f"is_running: {e}")
            return False

    def set_exit_callback(self, callback: Optional[ExitCallback]):
        # systemd сам рестартит ядро (Restart=on-failure); отдельный монитор не нужен.
        self._exit_callback = callback

    @classmethod
    def _gen_cmd(cls, config_path: str) -> List[str]:
        return [cls.CORE_PATH, "-f", config_path, "-d", cls.RESOURCE_DIR]

    @classmethod
    def check_config(cls, config_path: str) -> bool:
        command = cls._gen_cmd(config_path)
        command.append("-t")
        logger.debug(f"check_config: {' '.join(command)}")
        try:
            return_code = subprocess.call(command)
        except Exception as e:
            logger.error(f"check_config: failed with {e}")
            raise
        logger.debug(f"check_config: return code: {return_code}")
        return return_code == 0

    @classmethod
    def get_version(cls) -> str:
        try:
            output = subprocess.check_output([cls.CORE_PATH, "-v"])
        except Exception as e:
            logger.error(f"get_version: failed with {str(e)}")
            return ""
        for s in output.decode().split(" "):
            if s.startswith("v"):
                return s.strip()
        return ""

    @classmethod
    def kill(cls, timeout: Optional[float] = None) -> bool:
        # Сначала останавливаем юнит, затем добиваем процесс на всякий случай.
        try:
            _systemctl_user("stop", UNIT, timeout=timeout or 15)
        except Exception as e:
            logger.warning(f"kill: unit stop failed: {e}")
        try:
            subprocess.run(["pkill", "-KILL", "-x", cls.BIN_NAME],
                           capture_output=True, text=True, timeout=timeout)
        except Exception as e:
            logger.error(f"kill core: failed with {e}")
            return False
        return True
