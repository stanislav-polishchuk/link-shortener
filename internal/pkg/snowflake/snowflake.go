package snowflake

import (
	"errors"
	"sync"
	"time"
)

// Epoch is set to January 1, 2025 Midnight UTC
var Epoch int64 = 1735689600000

const (
	nodeBits  = 3
	stepBits  = 4
	nodeMax   = -1 ^ (-1 << nodeBits)
	stepMask  = -1 ^ (-1 << stepBits)
	timeShift = nodeBits + stepBits
	nodeShift = stepBits
	timeUnit  = 10 // 10ms resolution
)

type Node struct {
	mu        sync.Mutex
	timestamp int64
	nodeID    int64
	step      int64
}

func NewNode(nodeID int64) (*Node, error) {
	if nodeID < 0 || nodeID > nodeMax {
		return nil, errors.New("node ID must be between 0 and 7")
	}

	return &Node{
		timestamp: 0,
		nodeID:    nodeID,
		step:      0,
	}, nil
}

func (n *Node) Generate() int64 {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Get time in units of 10ms
	now := time.Now().UnixMilli() / timeUnit

	if now < n.timestamp {
		now = n.timestamp
	}

	if n.timestamp == now {
		n.step = (n.step + 1) & stepMask
		if n.step == 0 {
			for now <= n.timestamp {
				now = time.Now().UnixMilli() / timeUnit
			}
		}
	} else {
		n.step = 0
	}

	n.timestamp = now

	return ((now - (Epoch / timeUnit)) << timeShift) |
		(n.nodeID << nodeShift) |
		(n.step)
}
