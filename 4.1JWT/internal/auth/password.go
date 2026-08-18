// Package auth 提供密码哈希与 JWT 签发/校验，不依赖 Gin，便于单独单测。
package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// bcrypt 成本：DefaultCost=10。数字越大越慢、越抗暴力破解。
// 72 字节是 bcrypt 明文上限，超过会被静默截断，所以注册时必须先校验长度。
const bcryptCost = bcrypt.DefaultCost

// HashPassword 把明文密码变成不可逆哈希。入库只存哈希，永远不要存明文。
func HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("bcrypt 哈希失败: %w", err)
	}
	return string(hash), nil
}

// CheckPassword 用恒定时间比较明文与哈希，避免时序攻击泄露「密码差在哪一位」。
// 校验失败时只返回错误，不要区分「用户不存在」和「密码错误」（防用户枚举）。
func CheckPassword(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
