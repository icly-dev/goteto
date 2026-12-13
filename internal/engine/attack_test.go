package engine

import "testing"

func TestGarbageAttackCountsOffenseBeforeCancellation(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "combo blocking", GarbageCap: 8, HasGarbage: true})
	for _, row := range []int{18, 19, 20} {
		for x := 0; x < 10; x++ {
			if x == 3 {
				continue
			}
			e.board.state[row][x] = &tile{mino: MinoGarbage}
		}
	}
	e.garbage.receive(-100, incomingGarbage{amount: 2, size: 1})
	e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
	e.falling.rotation = 1
	e.falling.x = 1
	e.falling.y = 21.5
	e.lock(false)

	st := e.Stats()
	if st.Lines != 3 {
		t.Fatalf("cleared %d lines, want 3", st.Lines)
	}
	if st.GarbageAttack != 2 {
		t.Fatalf("attack %d, want 2: a triple sends 2 and the client counts the full offense", st.GarbageAttack)
	}
	if st.GarbageSent != 0 {
		t.Fatalf("sent %d, want 0: the two queued rows cancel the whole triple", st.GarbageSent)
	}
}

func TestGarbageLessRoomsCountNoAttack(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "combo blocking", GarbageCap: 8, Opponents: []int64{7}, CollectAttacks: true})
	for _, row := range []int{18, 19, 20} {
		for x := 0; x < 10; x++ {
			if x == 3 {
				continue
			}
			e.board.state[row][x] = &tile{mino: MinoGarbage}
		}
	}
	e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
	e.falling.rotation = 1
	e.falling.x = 1
	e.falling.y = 21.5
	e.lock(false)

	st := e.Stats()
	if st.Lines != 3 {
		t.Fatalf("cleared %d lines, want 3", st.Lines)
	}
	if st.GarbageAttack != 0 || st.GarbageSent != 0 {
		t.Fatalf("attack %d sent %d, want 0/0: hasgarbage=false counts neither", st.GarbageAttack, st.GarbageSent)
	}
	if sent := e.TakeAttacks(); len(sent) != 0 {
		t.Fatalf("sent %d packets, want none without hasgarbage", len(sent))
	}
}

func TestAttackIsSentInEveryPassthroughMode(t *testing.T) {
	for _, mode := range []string{"zero", "consistent", "limited", "full", "none"} {
		e := New(Config{Buffer: 20, Passthrough: true, PassthroughMode: mode, Opponents: []int64{7}, CollectAttacks: true})
		e.igeh.originX, e.igeh.originY = 4, 23
		e.igeh.send(3)
		sent := e.TakeAttacks()
		if len(sent) != 1 || sent[0].Amount != 3 || sent[0].Target != 7 {
			t.Fatalf("mode %q: sent %+v, want one packet of 3 to player 7", mode, sent)
		}
		if sent[0].X != 4 || sent[0].Y != 23 {
			t.Fatalf("mode %q: origin %d,%d, want 4,23", mode, sent[0].X, sent[0].Y)
		}
	}
}

func TestAttackCarriesTheAckOfReceivedGarbage(t *testing.T) {
	e := New(Config{Buffer: 20, Passthrough: true, PassthroughMode: "zero", Opponents: []int64{7}, CollectAttacks: true})
	e.Tick([]Input{ackedInteraction(9, 7)})
	e.igeh.send(5)
	sent := e.TakeAttacks()
	if len(sent) != 1 {
		t.Fatalf("sent %d packets, want 1", len(sent))
	}
	if sent[0].AckIID != 9 {
		t.Fatalf("ack %d, want 1: the packet must acknowledge the garbage we received", sent[0].AckIID)
	}
}

func TestAttackAckIgnoresUnackedModes(t *testing.T) {
	e := New(Config{Buffer: 20, Passthrough: true, PassthroughMode: "none", Opponents: []int64{7}, CollectAttacks: true})
	e.Tick([]Input{garbageInteraction(2, 1, 0, 0, 7)})
	e.igeh.send(5)
	sent := e.TakeAttacks()
	if len(sent) != 1 {
		t.Fatalf("sent %d packets, want 1", len(sent))
	}
	if sent[0].AckIID != 0 {
		t.Fatalf("ack %d, want 0: passthrough none does not track acknowledgements", sent[0].AckIID)
	}
}

func TestAttackSinkReportsSurgeAndCancellation(t *testing.T) {
	e := New(Config{
		Seed: 1, Width: 10, Height: 20, Buffer: 20,
		GarbageBlocking: "combo blocking", GarbageCap: 8,
		HasGarbage: true, Opponents: []int64{7},
		B2BCharging: true, B2BChargeAt: 4,
	})
	for _, row := range []int{18, 19, 20} {
		for x := 0; x < 10; x++ {
			if x == 3 {
				continue
			}
			e.board.state[row][x] = &tile{mino: MinoGarbage}
		}
	}
	e.garbage.receive(-100, incomingGarbage{amount: 2, size: 1})
	e.stats.B2B = 6

	var events []AttackEvent
	e.SetAttackSink(func(ev AttackEvent) { events = append(events, ev) })
	e.lastSpin = SpinNone
	e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
	e.falling.rotation = 1
	e.falling.x = 1
	e.falling.y = 21.5
	e.lock(false)

	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	ev := events[0]
	if ev.B2BBefore != 6 || ev.B2BAfter != 0 {
		t.Fatalf("b2b %d -> %d, want 6 -> 0", ev.B2BBefore, ev.B2BAfter)
	}
	if ev.NormalRaw != 2 || ev.SurgeRaw != 2 || ev.Multiplier != 1 {
		t.Fatalf("raw normal=%v surge=%d multiplier=%v, want 2, 2, 1", ev.NormalRaw, ev.SurgeRaw, ev.Multiplier)
	}
	if ev.Lines != 3 || ev.Piece != MinoI || ev.Spin != SpinNone {
		t.Fatalf("clear = %s/%s/%d, want I/none/3", ev.Piece, ev.Spin, ev.Lines)
	}

	want := []AttackPacket{
		{Kind: AttackSurge, Amount: 1, Canceled: 1, Sent: 0},
		{Kind: AttackSurge, Amount: 1, Canceled: 1, Sent: 0},
		{Kind: AttackNormal, Amount: 2, Canceled: 0, Sent: 2},
	}
	if len(ev.Packets) != len(want) {
		t.Fatalf("packets = %+v, want %+v", ev.Packets, want)
	}
	for i := range want {
		if ev.Packets[i] != want[i] {
			t.Fatalf("packet %d = %+v, want %+v", i, ev.Packets[i], want[i])
		}
	}
}

func ackedInteraction(iid int, gameid int64) Input {
	return Input{Type: "ige", IGE: IGEData{
		Type: "interaction",
		Data: IGEInner{Type: "garbage", Amount: 2, Size: 1, IID: iid, GameID: gameid},
	}}
}

func TestGarbageLessRoomsDoNotTank(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageEntry: "instant", GarbageCap: 8})
	e.garbage.receive(-100, incomingGarbage{amount: 4, size: 1})
	e.tankNow()
	if got := e.board.garbageRows(); got != 0 {
		t.Fatalf("tanked %d garbage rows without hasgarbage; the client's TakeAllDamage returns early", got)
	}
}

func TestGarbageReceivedCountsCappedPackets(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}, GarbageAbsoluteCap: 2})
	e.Tick([]Input{garbageInteraction(5, 1, 0, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 5 {
		t.Fatalf("received %d, want the whole packet of 5: the client counts the amount at arrival, before the absolute cap truncates the queue", got)
	}
	if got := e.garbage.size(); got != 2 {
		t.Fatalf("queued %d rows, want the cap of 2", got)
	}
}
