package main

import (
 "fmt"
 "runtime"
 "syscall"
 "unsafe"
)

var u=syscall.NewLazyDLL("user32.dll")
var gd=syscall.NewLazyDLL("gdi32.dll")
var k=syscall.NewLazyDLL("kernel32.dll")
var (
 register=u.NewProc("RegisterClassExW"); create=u.NewProc("CreateWindowExW"); def=u.NewProc("DefWindowProcW"); show=u.NewProc("ShowWindow"); update=u.NewProc("UpdateWindow"); getmsg=u.NewProc("GetMessageW"); translate=u.NewProc("TranslateMessage"); dispatch=u.NewProc("DispatchMessageW"); postquit=u.NewProc("PostQuitMessage"); loadcursor=u.NewProc("LoadCursorW"); loadicon=u.NewProc("LoadIconW"); beginpaint=u.NewProc("BeginPaint"); endpaint=u.NewProc("EndPaint"); fillrect=u.NewProc("FillRect"); invalidate=u.NewProc("InvalidateRect"); settimer=u.NewProc("SetTimer"); killtimer=u.NewProc("KillTimer"); adjust=u.NewProc("AdjustWindowRectEx"); metrics=u.NewProc("GetSystemMetrics"); drawtext=u.NewProc("DrawTextW"); dpi=u.NewProc("SetProcessDPIAware"); getmodule=k.NewProc("GetModuleHandleW"); messagebox=u.NewProc("MessageBoxW")
 brush=gd.NewProc("CreateSolidBrush"); del=gd.NewProc("DeleteObject"); selectobj=gd.NewProc("SelectObject"); compatdc=gd.NewProc("CreateCompatibleDC"); compatbmp=gd.NewProc("CreateCompatibleBitmap"); deletedc=gd.NewProc("DeleteDC"); bitblt=gd.NewProc("BitBlt"); textcolor=gd.NewProc("SetTextColor"); bkmode=gd.NewProc("SetBkMode"); createfont=gd.NewProc("CreateFontW")
)
type rect struct{L,T,R,B int32}
type wndclass struct{Size,Style uint32;WndProc uintptr;ClsExtra,WndExtra int32;Instance,Icon,Cursor,Background,MenuName,ClassName,IconSmall uintptr}
type msg struct{Hwnd uintptr;Message uint32;WParam,LParam uintptr;Time uint32;X,Y int32;Private uint32}
type paintstruct struct{DC uintptr;Erase int32;Paint rect;Restore,IncUpdate int32;Reserved [32]byte}
const W,H=576,526
const bx,by,cell=24,72,22
var g game
var font, strong, big uintptr
var timerMS int
var ink=rgb(38,38,47)
func rgb(r,g,b int)uintptr{return uintptr(r|g<<8|b<<16)}
func wide(s string)*uint16{p,_:=syscall.UTF16PtrFromString(s);return p}
func ptr(p unsafe.Pointer)uintptr{return uintptr(p)}
func fill(dc uintptr,x,y,w,h int,c uintptr){if w<=0||h<=0{return};r:=rect{int32(x),int32(y),int32(x+w),int32(y+h)};b,_,_:=brush.Call(c);fillrect.Call(dc,ptr(unsafe.Pointer(&r)),b);del.Call(b)}
func txt(dc uintptr,s string,x,y,w,h int, f,c uintptr, flags uintptr){old,_,_:=selectobj.Call(dc,f);textcolor.Call(dc,c);bkmode.Call(dc,1);r:=rect{int32(x),int32(y),int32(x+w),int32(y+h)};drawtext.Call(dc,ptr(unsafe.Pointer(wide(s))),^uintptr(0),ptr(unsafe.Pointer(&r)),flags|0x20|0x4|0x800);selectobj.Call(dc,old)}
func bevel(dc uintptr,x,y,w,h int,raised bool){a,b:=rgb(255,255,255),rgb(127,126,117);if !raised {a,b=b,a};fill(dc,x,y,w,1,a);fill(dc,x,y,1,h,a);fill(dc,x,y+h-1,w,1,b);fill(dc,x+w-1,y,1,h,b)}
func button(dc uintptr,label string,x,y,w int){fill(dc,x,y,w,30,rgb(239,237,226));bevel(dc,x,y,w,30,true);fill(dc,x+1,y+1,w-2,1,rgb(255,255,255));txt(dc,label,x,y,w,30,font,ink,1)}
func draw(dc uintptr){
 fill(dc,0,0,W,H,rgb(236,233,216));
 fill(dc,0,0,W,54,rgb(250,249,242));fill(dc,0,53,W,1,rgb(172,169,155));
 txt(dc,"Purple Snake",24,4,210,24,strong,rgb(66,39,107),0);txt(dc,"CLASSIC ARCADE",24,27,210,17,font,rgb(104,100,112),0)
 txt(dc,fmt.Sprintf("Score: %04d",g.score),230,5,105,24,strong,ink,0);txt(dc,fmt.Sprintf("Best: %04d",g.best),348,5,105,24,strong,ink,0);txt(dc,fmt.Sprintf("Level %d",g.level()),464,5,88,24,strong,ink,2)
 txt(dc,fmt.Sprintf("Length: %d",len(g.snake)),230,29,322,17,font,rgb(94,90,100),0)
 fill(dc,bx-3,by-3,cols*cell+6,rows*cell+6,rgb(179,176,164));bevel(dc,bx-3,by-3,cols*cell+6,rows*cell+6,false)
 fill(dc,bx,by,cols*cell,rows*cell,rgb(251,250,244));
 for x:=1;x<cols;x++ {fill(dc,bx+x*cell,by,1,rows*cell,rgb(232,230,222))};for y:=1;y<rows;y++ {fill(dc,bx,by+y*cell,cols*cell,1,rgb(232,230,222))}
 if g.state!=4 {x,y:=bx+g.food.x*cell,by+g.food.y*cell;fill(dc,x+10,y+3,3,5,rgb(81,118,57));fill(dc,x+5,y+8,13,11,rgb(166,34,47));fill(dc,x+3,y+9,17,8,rgb(198,46,56));fill(dc,x+6,y+9,4,3,rgb(255,164,155));fill(dc,x+7,y+18,9,2,rgb(140,27,47))}
 for i:=len(g.snake)-1;i>=0;i-- {p:=g.snake[i];x,y:=bx+p.x*cell,by+p.y*cell; base:=rgb(113,63,177);if i==0 {base=rgb(89,43,150)};fill(dc,x+1,y+1,20,20,base);fill(dc,x+2,y+2,18,2,rgb(177,130,226));fill(dc,x+2,y+2,2,18,rgb(158,105,211));fill(dc,x+3,y+19,17,2,rgb(67,31,116));fill(dc,x+19,y+3,2,17,rgb(67,31,116));if i==0 {if g.dir.x!=0 {ex:=x+14;if g.dir.x<0{ex=x+5};fill(dc,ex,y+5,3,3,rgb(255,255,255));fill(dc,ex,y+14,3,3,rgb(255,255,255))}else{ey:=y+14;if g.dir.y<0{ey=y+5};fill(dc,x+5,ey,3,3,rgb(255,255,255));fill(dc,x+14,ey,3,3,rgb(255,255,255))}}}
 if g.state!=1 {title,sub:="Ready to play?","Press Space or an arrow key to start";switch g.state{case 2:title,sub="Paused","Press Space to resume";case 3:title,sub="Game over",fmt.Sprintf("Final score: %d   |   Press Space to retry",g.score);case 4:title,sub="You win!","The entire board is yours. Press Space to play again."};x,y:=108,208;fill(dc,x+4,y+4,360,94,rgb(183,180,171));fill(dc,x,y,360,94,rgb(245,242,232));bevel(dc,x,y,360,94,true);fill(dc,x+1,y+1,358,4,rgb(110,63,170));txt(dc,title,x+8,y+12,344,35,big,rgb(77,38,133),1);txt(dc,sub,x+8,y+48,344,30,font,ink,1)}
 label:="Start";switch g.state{case 1:label="Pause";case 2:label="Resume";case 3,4:label="Play again"};button(dc,label,24,482,106);button(dc,"New Game",138,482,106);txt(dc,"Arrow keys / WASD    Space: pause    F2: restart",254,482,298,30,font,rgb(79,76,84),2)
}
func arm(hwnd uintptr){v:=g.interval();if timerMS!=v{killtimer.Call(hwnd,1);settimer.Call(hwnd,1,uintptr(v),0);timerMS=v}}
func refresh(hwnd uintptr){arm(hwnd);invalidate.Call(hwnd,0,0)}
func proc(hwnd,m,w,l uintptr)uintptr{
 switch m {
 case 0x1: // create
  arm(hwnd);return 0
 case 0xF: // paint
  var p paintstruct;dc,_,_:=beginpaint.Call(hwnd,ptr(unsafe.Pointer(&p)));mem,_,_:=compatdc.Call(dc);bmp,_,_:=compatbmp.Call(dc,W,H);if mem!=0&&bmp!=0 {old,_,_:=selectobj.Call(mem,bmp);draw(mem);bitblt.Call(dc,0,0,W,H,mem,0,0,0x00CC0020);selectobj.Call(mem,old)}else{draw(dc)};if bmp!=0{del.Call(bmp)};if mem!=0{deletedc.Call(mem)};endpaint.Call(hwnd,ptr(unsafe.Pointer(&p)));return 0
 case 0x14:return 1
 case 0x113:if w==1&&g.state==1{g.step();refresh(hwnd)};return 0
 case 0x100:
  switch w{case 0x25,0x41:g.turn(point{-1,0});case 0x26,0x57:g.turn(point{0,-1});case 0x27,0x44:g.turn(point{1,0});case 0x28,0x53:g.turn(point{0,1});case 0x20,0x50:if l&(1<<30)==0{g.toggle()};case 0x71,0x52:if l&(1<<30)==0{g.reset()};case 0x1B:if g.state==1{g.state=2};default:return 0};refresh(hwnd);return 0
 case 0x201:x,y:=int(int16(l&0xffff)),int(int16((l>>16)&0xffff));if y>=482&&y<512{if x>=24&&x<130{g.toggle()}else if x>=138&&x<244{g.reset()}};refresh(hwnd);return 0
 case 0x8:if g.state==1{g.state=2;refresh(hwnd)};return 0
 case 0x2:killtimer.Call(hwnd,1);postquit.Call(0);return 0
 };r,_,_:=def.Call(hwnd,m,w,l);return r
}
func newfont(height,weight int)uintptr{f,_,_:=createfont.Call(uintptr(-height),0,0,0,uintptr(weight),0,0,0,1,0,0,5,0,ptr(unsafe.Pointer(wide("Tahoma"))));return f}
func main(){
 runtime.LockOSThread();dpi.Call();font=newfont(12,400);strong=newfont(15,700);big=newfont(24,700);defer del.Call(font);defer del.Call(strong);defer del.Call(big);g.reset()
 inst,_,_:=getmodule.Call(0);cur,_,_:=loadcursor.Call(0,32512);ico,_,_:=loadicon.Call(0,32512);name:=wide("PurpleSnakeClassicWindow");wc:=wndclass{Style:3,WndProc:syscall.NewCallback(proc),Instance:inst,Icon:ico,Cursor:cur,ClassName:ptr(unsafe.Pointer(name)),IconSmall:ico};wc.Size=uint32(unsafe.Sizeof(wc));a,_,_:=register.Call(ptr(unsafe.Pointer(&wc)));if a==0{messagebox.Call(0,ptr(unsafe.Pointer(wide("Unable to register game window."))),ptr(unsafe.Pointer(wide("Purple Snake"))),0x10);return}
 style:=uintptr(0x00CA0000);r:=rect{0,0,W,H};adjust.Call(ptr(unsafe.Pointer(&r)),style,0,0);ww,hh:=int(r.R-r.L),int(r.B-r.T);sw,_,_:=metrics.Call(0);sh,_,_:=metrics.Call(1);x,y:=(int(sw)-ww)/2,(int(sh)-hh)/2;if x<0{x=0};if y<0{y=0}
 hwnd,_,_:=create.Call(0,ptr(unsafe.Pointer(name)),ptr(unsafe.Pointer(wide("Purple Snake - Classic Edition"))),style,uintptr(x),uintptr(y),uintptr(ww),uintptr(hh),0,0,inst,0);if hwnd==0{messagebox.Call(0,ptr(unsafe.Pointer(wide("Unable to create game window."))),ptr(unsafe.Pointer(wide("Purple Snake"))),0x10);return};show.Call(hwnd,5);update.Call(hwnd);var m msg;for{v,_,_:=getmsg.Call(ptr(unsafe.Pointer(&m)),0,0,0);if int32(v)<=0{break};translate.Call(ptr(unsafe.Pointer(&m)));dispatch.Call(ptr(unsafe.Pointer(&m)))}
}
