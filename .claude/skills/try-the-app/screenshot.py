# Captures the window of one process on Windows: screenshot.py PROCESS_ID FILE.png
import ctypes,sys,time
from ctypes import wintypes as w
from PIL import Image
u=ctypes.windll.user32; g=ctypes.windll.gdi32; u.SetProcessDPIAware()
for f in (u.GetWindowDC,g.CreateCompatibleDC,g.CreateCompatibleBitmap,g.SelectObject): f.restype=ctypes.c_void_p
pid=int(sys.argv[1]); hit=[]
@ctypes.WINFUNCTYPE(w.BOOL,w.HWND,w.LPARAM)
def cb(h,_):
    p=w.DWORD(); u.GetWindowThreadProcessId(h,ctypes.byref(p)); r=w.RECT(); u.GetWindowRect(h,ctypes.byref(r))
    if p.value==pid and u.IsWindowVisible(h) and r.right-r.left>200: hit.append((h,r.right-r.left,r.bottom-r.top))
    return True
u.EnumWindows(cb,0); h,W,H=hit[0]
dc=ctypes.c_void_p(u.GetWindowDC(w.HWND(h))); m=ctypes.c_void_p(g.CreateCompatibleDC(dc)); b=ctypes.c_void_p(g.CreateCompatibleBitmap(dc,W,H))
g.SelectObject(m,b); u.PrintWindow(w.HWND(h),m,2)
hdr=(ctypes.c_int32*10)(40,W,-H,1|(32<<16)); buf=ctypes.create_string_buffer(W*H*4)
g.GetDIBits(m,b,0,H,buf,hdr,0); Image.frombuffer('RGB',(W,H),buf,'raw','BGRX',0,1).save(sys.argv[2])
