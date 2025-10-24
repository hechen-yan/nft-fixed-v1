package service

import (
	"errors"
	"gin-user-center/app/common"
	"gin-user-center/app/database/mysql"
	"gin-user-center/app/model"
	"gin-user-center/app/util"
)

var logger = common.Logger

/**
 * 新增用户
 */
func AddAdminstrator(adminstrator model.Adminstrator) (admin model.Adminstrator, err error) {
	logger.Info("service AddUser param:", adminstrator)
	// 手机号格式校验
	if false == util.CheckPhone(adminstrator.Phone) {
		return admin, errors.New(common.INVALID_PHONE)
	}

	// 手机号是否已注册
	isExist := model.IsExist(adminstrator.Phone)
	if isExist {
		return admin, errors.New(common.PHONE_EXIST)
	}

	adminstrator.Salt = util.RandString(16)
	adminstrator.Password = util.Md5(adminstrator.Password, adminstrator.Salt)

	if err = mysql.DB.Create(&adminstrator).Error; err != nil {
		logger.Error("service addUser error:", err)
		return admin, err
	}
	return admin, nil
}

/**
* 管理员登录
 */
func AddAdminstratorLogin(phone string, password string) (adminstrator model.Adminstrator, err error) {
	logger.Infof("service login phone: %s, password: %s", phone, password)
	// 手机号格式校验
	if false == util.CheckPhone(phone) {
		return adminstrator, errors.New(common.INVALID_PHONE)
	}

	err = mysql.DB.Where(&model.Adminstrator{Phone: phone}).First(&adminstrator).Error
	if err != nil {
		logger.Error("service login error:", err)
		return adminstrator, errors.New(common.PHONE_NOT_EXIST)
	}

	if util.Md5(password, adminstrator.Salt) != adminstrator.Password {
		return adminstrator, errors.New(common.PASSWORS_ERROR)
	}

	return adminstrator, err
}

/*
 * 修改密码
 */
func UpdatePassword(phone, oldPassword, newPassword string) (err error) {
	logger.Infof("service AddUser UpdatePassword: %s %s %s", phone, oldPassword, newPassword)
	var user model.User
	// 手机号格式校验
	if false == util.CheckPhone(phone) {
		return errors.New(common.INVALID_PHONE)
	}

	// 查找用户信息
	err = mysql.DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return errors.New(common.PHONE_NOT_EXIST)
	}

	if util.Md5(oldPassword, user.Salt) != user.Password {
		return errors.New(common.OLD_PASSWORS_ERROR)
	}

	if oldPassword == newPassword {
		return errors.New(common.NEW_PASSWORD_SAME_AS_OLD)
	}

	password := util.Md5(newPassword, user.Salt)

	// 更新密码
	err = mysql.DB.Model(&user).Where("phone = ?", phone).Update("password", password).Error
	if err != nil {
		logger.Error("service UpdatePassword error:", err)
		return errors.New(common.UPDATE_PASSWORD_FAILD)
	}
	return nil
}
