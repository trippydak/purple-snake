package main
import "testing"
func TestGame(t *testing.T){var g game;g.reset();if g.state!=0||len(g.snake)!=4{t.Fatal(g)};g.toggle();for i:=0;i<5;i++{g.step()};if g.score!=10||len(g.snake)!=5||g.best!=10{t.Fatal(g)};for _,p:=range g.snake{if p==g.food{t.Fatal("food on snake")}};g.turn(point{-1,0});if g.next.x!=1{t.Fatal("reverse")};g.turn(point{0,-1});g.turn(point{-1,0});g.step();if g.dir.y!=-1{t.Fatal("double turn")};g.toggle();h:=g.snake[0];g.step();if g.snake[0]!=h{t.Fatal("pause")};g.toggle();for g.state==1{g.step()};if g.state!=3{t.Fatal("wall")};g.reset();if g.best!=10{t.Fatal("best")}}
func TestTail(t *testing.T){g:=game{snake:[]point{{1,1},{1,2},{0,2},{0,1}},dir:point{-1,0},next:point{-1,0},food:point{5,5},state:1};g.step();if g.state!=1||g.snake[0]!=(point{0,1}){t.Fatal(g)}}
func TestBody(t *testing.T){g:=game{snake:[]point{{1,1},{1,2},{0,2},{0,1},{0,0}},dir:point{-1,0},next:point{-1,0},food:point{5,5},state:1};g.step();if g.state!=3{t.Fatal(g)}}
