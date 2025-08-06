/*
*

	@author Yeoman
	@date:2022/4/12
	@Description
*/
package oss

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"gitlab.ikbvip.com/iec/mtm/backend/iec-mtm-common/utils/md5"
	"mime/multipart"
	"path"
	"strconv"
	"time"
)

type Bucket struct {
	bucket *oss.Bucket
}

type Config struct {
	Endpoint        string
	AccessKeyId     string
	AccessKeySecret string
	BucketName      string
}

type ossFile interface {
	UploadFile(url string, file *multipart.FileHeader, tenantCode string) (string, string, error)
	UploadByte(url string, file *bytes.Buffer, fileName string) (string, string, error)
	DeleteFile(key string) error
}

// NewBucket
// @Description: 实列化oss
// @param c
// @return *oss.Bucket
// @return error
func NewBucket(config Config) (*Bucket, error) {
	// 创建OSSClient实例。
	client, err := oss.New(config.Endpoint, config.AccessKeyId, config.AccessKeySecret)
	if err != nil {
		return nil, err
	}
	// 获取存储空间。
	b, err := client.Bucket(config.BucketName)
	if err != nil {
		return nil, err
	}
	return &Bucket{bucket: b}, nil
}

// UploadFile
// @Description:file模式上传阿里云
// @receiver *AliyunOSS
// @param c
// @param file
// @return string
// @return string
// @return error
func (b *Bucket) UploadFile(url string, file *multipart.FileHeader, tenantCode string) (string, string, error) {
	// 读取本地文件。
	f, openError := file.Open()
	if openError != nil {
		fmt.Sprintf("function file.Open() Failed" + openError.Error())
		return "", "", errors.New("function file.Open() Failed, err:" + openError.Error())
	}

	//上传阿里云路径 文件名格式 自己可以改 建议保证唯一性
	date := strconv.FormatInt(time.Now().Unix(), 10)
	fileName := md5.Encode([]byte(date))
	suffix := path.Ext(file.Filename)
	yunFileTmpPath := "uploads/" + date + "/" + fileName + suffix
	//商户独立资源目录
	if tenantCode != "" {
		yunFileTmpPath = md5.Encode([]byte(tenantCode)) + "/uploads/" + date + "/" + fileName + suffix
	}

	// 上传文件流。
	err := b.bucket.PutObject(yunFileTmpPath, f)
	if err != nil {
		fmt.Sprintf("function formUploader.Put() Failed" + err.Error())
		return "", "", errors.New("function formUploader.Put() Failed, err:" + err.Error())
	}

	return url + "/" + yunFileTmpPath, yunFileTmpPath, nil
}

// UploadByte
// @Description: 字节流上传阿里云
// @param c
// @param file 上传字节
// @param fileName "excel/" + strconv.FormatInt(time.Now().Unix(), 10) + "/" + download.FileName 自定义目录
// @return string
// @return string
// @return error
func (b *Bucket) UploadByte(url, fileName, tenantCode string, file *bytes.Buffer) (string, string, error) {
	// 指定存储类型为标准存储，缺省也为标准存储。
	storageType := oss.ObjectStorageClass(oss.StorageStandard)

	// 指定访问权限为公共读，缺省为继承bucket的权限。
	objectAcl := oss.ObjectACL(oss.ACLPublicRead)

	//上传阿里云路径 文件名格式 自己可以改 建议保证唯一性
	date := strconv.FormatInt(time.Now().Unix(), 10)
	yunFileTmpPath := "uploads/" + date + "/" + fileName
	//商户独立资源目录
	if tenantCode != "" {
		yunFileTmpPath = md5.Encode([]byte(tenantCode)) + "/uploads/" + date + "/" + fileName
	}

	err := b.bucket.PutObject(yunFileTmpPath, file, storageType, objectAcl)
	if err != nil {
		fmt.Sprintf("function formUploader.Put() Failed" + err.Error())
		return "", "", errors.New("function formUploader.Put() Failed, err:" + err.Error())
	}

	return url + "/" + yunFileTmpPath, yunFileTmpPath, nil
}

// DeleteFile
// @Description: 删除阿里云资源
// @receiver *AliyunOSS
// @param c
// @param key
// @return error
func (b *Bucket) DeleteFile(key string) error {
	// 删除单个文件。objectName表示删除OSS文件时需要指定包含文件后缀在内的完整路径，例如abc/efg/123.jpg。
	// 如需删除文件夹，请将objectName设置为对应的文件夹名称。如果文件夹非空，则需要将文件夹下的所有object删除后才能删除该文件夹。
	err := b.bucket.DeleteObject(key)
	if err != nil {
		fmt.Sprintf("function bucketManager.Delete() Filed" + err.Error())
		return errors.New("function bucketManager.Delete() Filed, err:" + err.Error())
	}
	return nil
}
