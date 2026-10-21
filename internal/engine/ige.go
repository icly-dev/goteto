package engine

type igeRecord struct {
	iid    int
	amount int
}

type igePlayer struct {
	incoming int
	outgoing []igeRecord
}

// igeHandler mirrors TETR.IO's garbage acking. Outgoing garbage is
// tracked until an opponent acknowledges it, which can cancel it.
type igeHandler struct {
	iid     int
	targets []int64
	players map[int64]*igePlayer
	collect bool
	track   bool
	sent    []Attack
	originX int
	originY int
}

// Attack is one garbage packet sent to an opponent. X and Y are the client's
// rendering hints; AckIID is the highest id received from the target.
type Attack struct {
	Target int64
	IID    int
	AckIID int
	Amount int
	X      int
	Y      int
}

func newIGEHandler(targets []int64, collect bool) *igeHandler {
	h := &igeHandler{targets: append([]int64(nil), targets...), players: make(map[int64]*igePlayer), collect: collect}
	for _, t := range targets {
		h.players[t] = &igePlayer{}
	}
	return h
}

func (h *igeHandler) player(id int64) *igePlayer {
	p := h.players[id]
	if p == nil {
		p = &igePlayer{}
		h.players[id] = p
	}
	return p
}

func (h *igeHandler) setTargets(targets []int64) {
	h.targets = append(h.targets[:0], targets...)
	for _, t := range targets {
		h.player(t)
	}
}

func (h *igeHandler) send(amount int) {
	if amount <= 0 {
		return
	}
	for _, target := range h.targets {
		h.iid++
		p := h.player(target)
		if h.track {
			p.outgoing = append(p.outgoing, igeRecord{iid: h.iid, amount: amount})
		}
		if h.collect {
			h.sent = append(h.sent, Attack{Target: target, IID: h.iid, AckIID: p.incoming, Amount: amount, X: h.originX, Y: h.originY})
		}
	}
}

func (h *igeHandler) receive(playerID int64, ackiid, iid, amount int) int {
	p := h.player(playerID)
	if iid > p.incoming {
		p.incoming = iid
	}
	running := amount
	kept := p.outgoing[:0]
	for _, item := range p.outgoing {
		if item.iid <= ackiid {
			continue
		}
		amt := item.amount
		if amt > running {
			amt = running
		}
		item.amount -= amt
		running -= amt
		if item.amount > 0 {
			kept = append(kept, item)
		}
	}
	p.outgoing = kept
	return running
}
