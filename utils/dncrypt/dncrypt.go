package dncrypt

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
)

//16,24,32位字符串的话，分别对应AES-128，AES-192，AES-256 加密方法
//
// AesEncrypt
//  @Description: 加密
//  @param origData
//  @param key 秘钥
//  @param iv 偏移IV
//  @return []byte
//  @return error
//
func AesEncrypt(origData, key, iv []byte) ([]byte, error) {
	if key == nil || len(key) != 16 {
		return nil, nil
	}
	if iv != nil && len(iv) != 16 {
		return nil, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	blockSize := block.BlockSize()
	origData = PKCS5Padding(origData, blockSize)
	blockMode := cipher.NewCBCEncrypter(block, iv[:blockSize])
	crypted := make([]byte, len(origData))
	// 根据CryptBlocks方法的说明，如下方式初始化crypted也可以
	blockMode.CryptBlocks(crypted, origData)
	return crypted, nil
}

//
// AesDecrypt
//  @Description:解密
//  @param crypted
//  @param key 秘钥
//  @param iv 偏移
//  @return []byte
//  @return error
//
func AesDecrypt(crypted, key []byte, iv []byte) ([]byte, error) {
	if key == nil || len(key) != 16 {
		return nil, nil
	}
	if iv != nil && len(iv) != 16 {
		return nil, nil
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	blockSize := block.BlockSize()
	blockMode := cipher.NewCBCDecrypter(block, iv[:blockSize])
	origData := make([]byte, len(crypted))
	blockMode.CryptBlocks(origData, crypted)
	origData = PKCS5UnPadding(origData)
	return origData, nil
}

//
// PKCS5Padding
//  @Description:
//  @param ciphertext
//  @param blockSize
//  @return []byte
//
func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

//
// PKCS5UnPadding
//  @Description:
//  @param origData
//  @return []byte
//
func PKCS5UnPadding(origData []byte) []byte {
	length := len(origData)
	// 去掉最后一个字节 unpadding 次
	unpadding := int(origData[length-1])
	return origData[:(length - unpadding)]
}
