package protocols

import (
	"bytes"
	"encoding/binary"
	"errors"
)

type C_Recharge_Role_Recharge struct {
	RechargeID   int32
	RechargeNum  int32
	IsUseVoucher int32
	WxPayType    int32
}

func (p *C_Recharge_Role_Recharge) Encode() []byte {
	buffer := new(bytes.Buffer)
	binary.Write(buffer, binary.LittleEndian, p.RechargeID)
	binary.Write(buffer, binary.LittleEndian, p.RechargeNum)
	binary.Write(buffer, binary.LittleEndian, p.IsUseVoucher)
	binary.Write(buffer, binary.LittleEndian, p.WxPayType)
	return buffer.Bytes()
}

func (p *C_Recharge_Role_Recharge) Decode(buffer *bytes.Buffer, key uint8) error {
	if key != 0 {
		for i := 0; i < buffer.Len(); i++ {
			buffer.Bytes()[i] ^= byte(key)
		}
	}
	if buffer.Len() < 16 {
		return errors.New("message length error")
	}
	binary.Read(buffer, binary.LittleEndian, &p.RechargeID)
	binary.Read(buffer, binary.LittleEndian, &p.RechargeNum)
	binary.Read(buffer, binary.LittleEndian, &p.IsUseVoucher)
	binary.Read(buffer, binary.LittleEndian, &p.WxPayType)
	return nil
}

type S_Recharge_Role_Recharge struct {
	Errorcode     int32
	RechargeID    int32
	RechargeNum   int32
	RechargeValue string
	Prize         []T_Reward
	WxPayType     int32
}

func (p *S_Recharge_Role_Recharge) Encode() []byte {
	buffer := new(bytes.Buffer)
	binary.Write(buffer, binary.LittleEndian, p.Errorcode)
	binary.Write(buffer, binary.LittleEndian, p.RechargeID)
	binary.Write(buffer, binary.LittleEndian, p.RechargeNum)
	binary.Write(buffer, binary.LittleEndian, uint32(len(p.RechargeValue)))
	buffer.WriteString(p.RechargeValue)
	binary.Write(buffer, binary.LittleEndian, uint32(len(p.Prize)))
	for _, v := range p.Prize {
		buffer.Write(v.Encode())
	}
	binary.Write(buffer, binary.LittleEndian, p.WxPayType)
	return buffer.Bytes()
}

func (p *S_Recharge_Role_Recharge) Decode(buffer *bytes.Buffer) error {
	if buffer.Len() < 16 {
		return errors.New("message length error")
	}
	binary.Read(buffer, binary.LittleEndian, &p.Errorcode)
	binary.Read(buffer, binary.LittleEndian, &p.RechargeID)
	binary.Read(buffer, binary.LittleEndian, &p.RechargeNum)
	var valueLen uint32
	binary.Read(buffer, binary.LittleEndian, &valueLen)
	if uint32(buffer.Len()) < valueLen+4 {
		return errors.New("message length error")
	}
	p.RechargeValue = string(buffer.Next(int(valueLen)))
	var prizeLen uint32
	binary.Read(buffer, binary.LittleEndian, &prizeLen)
	p.Prize = make([]T_Reward, prizeLen)
	for i := uint32(0); i < prizeLen; i++ {
		if err := p.Prize[i].Decode(buffer); err != nil {
			return err
		}
	}
	if buffer.Len() < 4 {
		return errors.New("message length error")
	}
	binary.Read(buffer, binary.LittleEndian, &p.WxPayType)
	return nil
}
