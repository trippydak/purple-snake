package main

import "math/rand"

const cols, rows = 24, 18

type point struct{ x,y int }
type game struct {
 snake []point
 dir, next point
 food point
 score, best int
 state int // 0 ready, 1 running, 2 paused, 3 lost, 4 won
 turned bool
}
func (g *game) reset() {
 g.snake=[]point{{12,9},{11,9},{10,9},{9,9}}
 g.dir=point{1,0}; g.next=g.dir; g.score=0; g.state=0; g.turned=false
 g.food=point{17,9}
}
func (g *game) turn(d point) {
 if g.state==0 { g.state=1 }
 if g.state!=1 || g.turned || (d.x == -g.dir.x && d.y == -g.dir.y) {return}
 g.next=d; g.turned=true
}
func (g *game) toggle() {
 switch g.state {case 0,2:g.state=1;case 1:g.state=2;case 3,4:g.reset();g.state=1}
}
func (g *game) level() int {return 1+g.score/50}
func (g *game) interval() int {v:=145-(g.level()-1)*12; if v<55{return 55};return v}
func (g *game) placeFood() {
 occupied:=map[point]bool{}; for _,p:=range g.snake {occupied[p]=true}
 free:=make([]point,0,cols*rows-len(g.snake));for y:=0;y<rows;y++ {for x:=0;x<cols;x++ {p:=point{x,y};if !occupied[p]{free=append(free,p)}}}
 if len(free)==0 {g.state=4;return};g.food=free[rand.Intn(len(free))]
}
func (g *game) step() {
 if g.state!=1{return};g.dir=g.next;g.turned=false
 h:=point{g.snake[0].x+g.dir.x,g.snake[0].y+g.dir.y}
 if h.x<0||h.y<0||h.x>=cols||h.y>=rows {g.state=3;return}
 grow:=h==g.food; n:=len(g.snake);if !grow {n--}
 for _,p:=range g.snake[:n] {if h==p {g.state=3;return}}
 g.snake=append([]point{h},g.snake[:n]...)
 if grow {g.score+=10;if g.score>g.best {g.best=g.score};g.placeFood()}
}
