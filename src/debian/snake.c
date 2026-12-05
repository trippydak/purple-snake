#define _POSIX_C_SOURCE 200809L
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/keysym.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <sys/stat.h>
#include <poll.h>
#include <assert.h>
#define N 24
#define M 20
#define CELL 20
#define W 520
#define H 570
#define BX 20
#define BY 108
#define MAX (N*M)
typedef struct { int x,y; } Point;
static Point snake[MAX], food, dir, next;
static int len,score,best,state,turn; /* 0 ready 1 running 2 paused 3 lost 4 won */
static char savepath[4096];
static Display *d; static Window w; static Pixmap pix; static GC gc; static XFontStruct *font,*large;
static int screen; static Atom closeatom;
static unsigned long bg,white,black,navy,gray,grid,purple,light,dark,red,green,blue;
static int eq(Point a,Point b){return a.x==b.x&&a.y==b.y;}
static int occupied(Point p,int count){for(int i=0;i<count;i++)if(eq(p,snake[i]))return 1;return 0;}
static void place(void){int k=rand()%(MAX-len);for(int y=0;y<M;y++)for(int x=0;x<N;x++){Point p={x,y};if(!occupied(p,len)&&k--==0){food=p;return;}}}
static void store(void){if(!savepath[0])return;FILE*f=fopen(savepath,"w");if(f){fprintf(f,"%d\n",best);fclose(f);}}
static void load(void){const char*h=getenv("HOME");if(!h)return;if(snprintf(savepath,sizeof savepath,"%s/.purple-snake-score",h)>=(int)sizeof savepath){savepath[0]=0;return;}FILE*f=fopen(savepath,"r");if(f){if(fscanf(f,"%d",&best)!=1||best<0)best=0;fclose(f);}}
static void reset(void){len=4;score=0;state=0;turn=0;dir=next=(Point){1,0};for(int i=0;i<len;i++)snake[i]=(Point){N/2-i,M/2};place();}
static int level(void){return 1+score/50;}
static int delay(void){int t=145-10*(level()-1);return t<55?55:t;}
static void tick(void){if(state!=1)return;dir=next;turn=0;Point p={snake[0].x+dir.x,snake[0].y+dir.y};int eat=eq(p,food);if(p.x<0||p.x>=N||p.y<0||p.y>=M||occupied(p,len-!eat)){state=3;return;}if(eat)len++;for(int i=len-1;i>0;i--)snake[i]=snake[i-1];snake[0]=p;if(eat){score+=10;if(score>best){best=score;store();}if(len==MAX){state=4;return;}place();}}
static void direction(int x,int y){if(state==0)state=1;if(state!=1||turn)return;if(x==-dir.x&&y==-dir.y)return;next=(Point){x,y};turn=1;}
static void toggle(void){if(state==0||state==2)state=1;else if(state==1)state=2;else{reset();state=1;}}
static unsigned long color(const char*s){XColor a,b;return XAllocNamedColor(d,DefaultColormap(d,screen),s,&a,&b)?a.pixel:BlackPixel(d,screen);}
static void rect(int x,int y,int ww,int hh,unsigned long c){XSetForeground(d,gc,c);XFillRectangle(d,pix,gc,x,y,ww,hh);}
static void line(int x,int y,int xx,int yy,unsigned long c){XSetForeground(d,gc,c);XDrawLine(d,pix,gc,x,y,xx,yy);}
static void txt(int x,int y,const char*s,unsigned long c,int big){XSetForeground(d,gc,c);XSetFont(d,gc,(big?large:font)->fid);XDrawString(d,pix,gc,x,y,s,strlen(s));}
static void center(int x,int y,const char*s,unsigned long c,int big){txt(x-XTextWidth(big?large:font,s,strlen(s))/2,y,s,c,big);}
static void bevel(int x,int y,int ww,int hh,int raised){rect(x,y,ww,hh,bg);line(x,y,x+ww-1,y,raised?white:gray);line(x,y,x,y+hh-1,raised?white:gray);line(x+ww-1,y,x+ww-1,y+hh-1,raised?gray:white);line(x,y+hh-1,x+ww-1,y+hh-1,raised?gray:white);}
static void paint(void){char b[80];rect(0,0,W,H,bg);rect(0,0,W,42,blue);txt(20,27,"PURPLE SNAKE",white,1);txt(385,26,"CLASSIC ARCADE",white,0);
const char*labels[]={"SCORE","HIGH SCORE","LENGTH","LEVEL"};int vals[]={score,best,len,level()};for(int i=0;i<4;i++){int x=20+i*122;bevel(x,52,114,45,0);txt(x+8,66,labels[i],navy,0);snprintf(b,sizeof b,"%04d",vals[i]);txt(x+8,87,b,black,1);}
bevel(BX-3,BY-3,N*CELL+6,M*CELL+6,0);rect(BX,BY,N*CELL,M*CELL,white);for(int i=0;i<=N;i++)line(BX+i*CELL,BY,BX+i*CELL,BY+M*CELL-1,grid);for(int i=0;i<=M;i++)line(BX,BY+i*CELL,BX+N*CELL-1,BY+i*CELL,grid);
if(state!=4){int x=BX+food.x*CELL,y=BY+food.y*CELL;XSetForeground(d,gc,red);XFillArc(d,pix,gc,x+3,y+5,14,13,0,360*64);line(x+10,y+6,x+11,y+2,green);line(x+11,y+3,x+15,y+2,green);rect(x+6,y+7,3,3,white);}
for(int i=len-1;i>=0;i--){int x=BX+snake[i].x*CELL,y=BY+snake[i].y*CELL;rect(x+1,y+1,19,19,dark);rect(x+2,y+2,16,16,purple);line(x+2,y+2,x+17,y+2,light);line(x+2,y+2,x+2,y+17,light);if(!i){int ex=x+9+dir.x*4,ey=y+9+dir.y*4;rect(ex+(dir.y? -4:0),ey+(dir.x?-4:0),3,3,white);rect(ex+(dir.y?4:0),ey+(dir.x?4:0),3,3,white);}}
if(state!=1){bevel(102,250,316,89,1);center(W/2,280,state==0?"Ready to play?":state==2?"Paused":state==3?"Game over":"You win!",navy,1);center(W/2,307,state==0?"Space or arrow key to start":state==2?"Press Space to resume":"Press Space or F2 to restart",black,0);}
bevel(20,520,110,28,1);center(75,539,"New Game",black,0);bevel(138,520,110,28,1);center(193,539,state==1?"Pause":"Play",black,0);txt(265,530,"Arrow keys / WASD",navy,0);txt(265,545,"Space: pause    F2: restart",navy,0);XCopyArea(d,pix,w,gc,0,0,W,H,0,0);XFlush(d);}
static long long now(void){struct timespec t;clock_gettime(CLOCK_MONOTONIC,&t);return (long long)t.tv_sec*1000+t.tv_nsec/1000000;}
static void selftest(void){reset();assert(len==4&&score==0&&!occupied(food,len));state=1;food=(Point){snake[0].x+1,snake[0].y};tick();assert(len==5&&score==10);direction(-1,0);assert(next.x==1);direction(0,-1);direction(-1,0);tick();assert(dir.y==-1);toggle();Point old=snake[0];tick();assert(eq(old,snake[0]));toggle();food=(Point){0,0};for(int i=0;i<M+1&&state==1;i++)tick();assert(state==3);reset();assert(state==0&&len==4);puts("Gameplay self-test passed");}
int main(int argc,char**argv){srand((unsigned)time(NULL));if(argc>1&&!strcmp(argv[1],"--self-test")){selftest();return 0;}load();reset();d=XOpenDisplay(NULL);if(!d){fputs("Purple Snake needs a graphical desktop (X11 or XWayland).\n",stderr);return 1;}screen=DefaultScreen(d);black=color("#202020");white=color("#ffffff");bg=color("#ece9d8");navy=color("#17356d");gray=color("#89877e");grid=color("#e9e8e0");purple=color("#813fc0");light=color("#c69aef");dark=color("#502379");red=color("#d33232");green=color("#418033");blue=color("#245ac1");w=XCreateSimpleWindow(d,RootWindow(d,screen),50,50,W,H,0,black,bg);XStoreName(d,w,"Purple Snake - Classic Edition");XSizeHints hints={0};hints.flags=PMinSize|PMaxSize;hints.min_width=hints.max_width=W;hints.min_height=hints.max_height=H;XSetWMNormalHints(d,w,&hints);XClassHint cls={"purple-snake","PurpleSnake"};XSetClassHint(d,w,&cls);closeatom=XInternAtom(d,"WM_DELETE_WINDOW",False);XSetWMProtocols(d,w,&closeatom,1);XSelectInput(d,w,ExposureMask|KeyPressMask|ButtonPressMask|StructureNotifyMask);gc=XCreateGC(d,w,0,NULL);font=XLoadQueryFont(d,"fixed");large=XLoadQueryFont(d,"9x15bold");if(!font)return 1;if(!large)large=font;pix=XCreatePixmap(d,w,W,H,DefaultDepth(d,screen));XMapWindow(d,w);long long due=now()+delay();int quit=0;while(!quit){while(XPending(d)){XEvent e;XNextEvent(d,&e);int prev=state;if(e.type==ClientMessage&&(Atom)e.xclient.data.l[0]==closeatom)quit=1;else if(e.type==DestroyNotify)quit=1;else if(e.type==KeyPress){KeySym k=XLookupKeysym(&e.xkey,0);switch(k){case XK_Up:case XK_w:direction(0,-1);break;case XK_Down:case XK_s:direction(0,1);break;case XK_Left:case XK_a:direction(-1,0);break;case XK_Right:case XK_d:direction(1,0);break;case XK_space:toggle();break;case XK_F2:reset();break;case XK_Escape:if(state==1)state=2;break;}}else if(e.type==ButtonPress&&e.xbutton.y>=520&&e.xbutton.y<=548){if(e.xbutton.x>=20&&e.xbutton.x<=130)reset();else if(e.xbutton.x>=138&&e.xbutton.x<=248)toggle();}if(prev!=1&&state==1)due=now()+delay();if(!quit)paint();}if(quit)break;if(state==1&&now()>=due){tick();due=now()+delay();paint();}struct pollfd fd={ConnectionNumber(d),POLLIN,0};int wait=state==1?(int)(due-now()):1000;poll(&fd,1,wait<0?0:wait);}XCloseDisplay(d);return 0;}
