package main

import "gadget"

type Player interface {
	Play(string)
	Stop()
}

/*func playList(device Player, songs []string) {
	for _, song := range songs {
		device.Play(song)
	}
	device.Stop()
}*/

func TryOut(player Player) {
	player.Play("Test Track")
	player.Stop()
	puk, ok := player.(gadget.TapeRecorder)
	if ok {
		puk.Record()
	}

}

func main() {

	TryOut(gadget.TapeRecorder{})
	TryOut(gadget.TapePlayer{})
	/*mixtape := []string{"Jessie's Girl", "Whip It", "9 to 5"}
	var player Player = gadget.TapePlayer{}
	playList(player, mixtape)
	player = gadget.TapeRecorder{}
	playList(player, mixtape)*/
}
