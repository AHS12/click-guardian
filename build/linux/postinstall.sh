#!/bin/sh
# After installing or removing: have the system notice the udev rule, the menu entry and
# the icons. Each tool may be missing on a minimal system, which is fine.

if command -v udevadm >/dev/null 2>&1 && [ -d /run/udev ]; then
    modprobe uinput 2>/dev/null || true
    udevadm control --reload || true
    udevadm trigger --subsystem-match=input --subsystem-match=misc --action=change || true
fi

if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database -q /usr/share/applications || true
fi

if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -q -t -f /usr/share/icons/hicolor || true
fi

exit 0
