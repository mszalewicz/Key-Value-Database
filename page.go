package main

import "unsafe"

const (
	pageSize   = 4096 // 4KB is the standard virtual memory page size on x86_64
	pageHeader = 16   // id(4) + flags(2) + count(2) + overflow(4) + padding(4)

	branchPageFlag   = 0x01  // 0001
	leafPageFlag     = 0x02  // 0010
	metaPageFlag     = 0x04  // 0100
	freelistPageFlag = 0x08  // 1000

	metaPageSize = 32 // meta struct fits in single page TODO: check if matches meta page size (compare all meta page fields)
)

type pageid uint32

type page struct {
	id       pageid
	flags    uint16
	count    uint16
	overflow uint32
}

type leaf struct {
    flags     uint32
    keySize   uint32
    valueSize uint32
}

type branch struct {
    pageid  pageid
    keySize uint32
}

func (p *page) leafPage(index uint16) *leaf {
    ptr := unsafe.Add(unsafe.Pointer(p), pageHeader + uintptr(index) * unsafe.Sizeof(leaf{}))
    return (*leaf)(ptr)
}

func (p *page) leafs() []leaf {
    if p.count == 0 {
        return nil
    }

    ptr := unsafe.Add(unsafe.Pointer(p), pageHeader)
    return unsafe.Slice((*leaf)(ptr), p.count)
}

func (p *page) branch(index uint16) *branch
func (p *page) branches() []branch

