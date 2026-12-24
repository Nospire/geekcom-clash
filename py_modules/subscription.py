import os
import shutil
from typing import Dict, Optional, Tuple

import core
import decky
from decky import logger
import utils

SUBSCRIPTIONS_DIR = os.path.join(decky.DECKY_PLUGIN_SETTINGS_DIR, "subscriptions")

SubscriptionDict = Dict[str, str]
Subscription = Tuple[str, str]

def get_path(filename: str) -> str:
    return os.path.join(SUBSCRIPTIONS_DIR, filename + ".yaml")

def _deduplicate_name(now_subs: SubscriptionDict, filename: str) -> Optional[str]:
    def check_exist(name) -> bool:
        is_exist = False
        for sub_name in now_subs:
            if sub_name == name:
                is_exist = True
                break
        return is_exist
    if check_exist(filename):
        available = False
        for i in range(100):
            if not check_exist(f'{filename}_{i}'):
                filename = f'{filename}_{i}'
                available = True
                break
        if not available:
            return None
    return filename

def import_sub(file_name: str, data: bytes, now_subs: SubscriptionDict) -> Tuple[bool, Subscription | str]:
    """
    Import subscription from file data
    Args:
        file_name: Original file name
        data: File content
        now_subs: Currently subscriptions list
    Returns:
        tuple(bool, Subscription | str)
        bool: Whether import success
        Subscription | str: Subscription detail or error message
    """
    if not os.path.exists(SUBSCRIPTIONS_DIR):
        os.mkdir(SUBSCRIPTIONS_DIR)

    filename = file_name or utils.rand_thing()
    if filename.lower().endswith('.yml'):
        filename = filename[:-4]
    if filename.lower().endswith('.yaml'):
        filename = filename[:-5]

    filename = _deduplicate_name(now_subs, filename)
    if filename is None:
        logger.error(f'import_sub: failed to deduplicate name: {filename}')
        return False, 'No available filename'

    filename = utils.sanitize_filename(filename)
    path = get_path(filename)
    logger.info(f'import_sub: saving to {path}')

    try:
        if os.path.exists(path):
            logger.warning(f'import_sub: file exists, removing ...')
            os.remove(path)
        with open(path, 'xb') as out_file:
            out_file.write(data)
    except Exception as e:
        logger.error(f"import_sub: io error: {e}")
        return False, f"IO error: {e}"

    valid = core.CoreController.check_config(path)
    if not valid:
        logger.error("import_sub: invalid config")
        try:
            os.remove(get_path(filename))
        except Exception as e:
            logger.error(f"import_sub: error removing file: {e}")
        return False, "Invalid config"

    return True, (filename, f"local://{filename}")

def duplicate_sub(subs: SubscriptionDict, name: str) -> Optional[str]:
    if name not in subs:
        return None
    new_name = _deduplicate_name(subs, name)
    if new_name is None:
        logger.error("duplicate_sub: failed to deduplicate name")
        return None
    try:
        shutil.copyfile(get_path(name), get_path(new_name))
    except Exception as e:
        logger.error(f"duplicate_sub: error {e}")
        return None
    return new_name
