package Igps

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/go-resty/resty/v2"
)

const (
	URL = "https://prod.zh.igpsport.com"
)

type Igps struct {
	client   *resty.Client // http客户端 resty
	userName string        // 用户名
	passWord string        // 密码
	token    string        // token
	filepath string        // 保存文件路径
}

// 创建igps对象
// username 用户名
// password 密码
// token token
// filePath 保存文件路径
// 用户名密码和token登录方式任选一个即可
func NewIgps(username, password, token, filePath string) *Igps {
	client := resty.New()
	if token != "" {
		client.SetHeader("Authorization", "Bearer "+token)
	}
	return &Igps{
		client:   client,
		userName: username,
		passWord: password,
		token:    token,
		filepath: filePath,
	}
}

type LoginReq struct {
	AppId    string `json:"appId"`
	UserName string `json:"username"`
	PassWord string `json:"password"`
}

type LoginRsp struct {
	Code    int    `json:"Code"`
	Message string `json:"Message"`
	Data    struct {
		TokenType    string `json:"token_type"`
		AccessToken  string `json:"access_token"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
		BoundPhone   bool   `json:"boundPhone"`
	} `json:"data"`
}

// 登录获取token
func (igps *Igps) Login() error {
	if igps.userName == "" || igps.passWord == "" {
		return errors.New("username or password is empty")
	}
	url := URL + "/service/auth/account/login"
	req := &LoginReq{
		AppId:    "igpsport-web",
		UserName: igps.userName,
		PassWord: igps.passWord,
	}
	rsp, err := igps.client.R().SetHeader("content-type", "application/json").SetBody(req).Post(url)
	if err != nil {
		return err
	}
	if !rsp.IsSuccess() {
		return errors.New(rsp.Status())
	}
	data := rsp.Body()
	ret := &LoginRsp{}
	json.Unmarshal(data, ret)
	if ret.Data.AccessToken == "" {
		return errors.New("AccessToken nil")
	}
	igps.token = ret.Data.AccessToken
	igps.client.SetHeader("Authorization", "Bearer "+ret.Data.AccessToken)
	return nil
}

type ActivityItem struct {
	RideId       int    `json:"RideId"`
	MemberId     int    `json:"MemberId"`
	MemberName   string `json:"MemberName"`
	MemberImg    string `json:"MemberImg"`
	Title        string `json:"Title"`
	StartTime    string `json:"StartTime"`
	ThumbPath    string `json:"ThumbPath"`
	RideDistance string `json:"RideDistance"`
	TotalAscent  string `json:"TotalAscent"`
	RecordTime   string `json:"RecordTime"`
	Praise       int    `json:"Praise"`
	IsMy         int    `json:"IsMy"`
	RideTag      string `json:"RideTag"`
	Metric       int    `json:"Metric"`
}

type Row struct {
	Id              string  `json:"id"`
	RideId          int     `json:"rideId"`
	ExerciseType    int     `json:"exerciseType"`
	Title           string  `json:"title"`
	StartTime       string  `json:"startTime"`
	RideDistance    float32 `json:"rideDistance"`
	TotalMovingTime float32 `json:"totalMovingTime"`
	AvgSpeed        float32 `json:"avgSpeed"`
	DataStatus      int     `json:"dataStatus"`
	ErrorType       int     `json:"errorType"`
	AnalysisStatus  int     `json:"analysisStatus"`
	Label           int     `json:"label"`
	IsOpen          int     `json:"isOpen"`
	UnRead          bool    `json:"unRead"`
	Icon            string  `json:"icon"`
}

type GetActivityListRsp struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Data    struct {
		PageNo    int   `json:"pageNo"`
		PageSize  int   `json:"pageSize"`
		TotalPage int   `json:"totalPage"`
		TotalRows int   `json:"totalRows"`
		Rows      []Row `json:"rows"`
	} `json:"data"`
}

// 获取活动概要列表
// pageNo: 页码
// startData：起始日期可为空，格式：2020-01-01
// endData：结束日期可为空，格式：2020-01-01
func (igps *Igps) GetActivityList(pageNo int, startData, endData string) (*GetActivityListRsp, error) {
	if pageNo < 1 {
		return nil, errors.New("pageNo must be greater than 0")
	}
	params := make(map[string]string)
	params["pageNo"] = strconv.Itoa(pageNo)
	params["pageSize"] = "20"
	params["reqType"] = "0"
	params["sort"] = "1"
	if startData != "" && endData != "" {
		params["beginTime"] = startData
		params["endTime"] = endData
	}
	url := URL + "/service/web-gateway/web-analyze/activity/queryMyActivity"
	rsp, err := igps.client.SetQueryParams(params).R().Get(url)
	if err != nil {
		return nil, err
	}
	if !rsp.IsSuccess() {
		return nil, errors.New(rsp.Status())
	}
	data := rsp.Body()
	ret := &GetActivityListRsp{}
	json.Unmarshal(data, ret)

	return ret, nil
}

type GetActivityDownLoadUrlRsp struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Data    string `json:"data"`
}

// 获取活动下载地址
// rideId: 活动id 可从GetActivityList获取
func (igps *Igps) GetActivityDownLoadUrl(rideId string) (string, error) {
	if rideId == "" {
		return "", errors.New("rideId is empty")
	}
	url := URL + "/service/web-gateway/web-analyze/activity/getDownloadUrl/" + rideId
	rsp, err := igps.client.R().Get(url)
	if err != nil {
		return "", err
	}
	if !rsp.IsSuccess() {
		return "", errors.New(rsp.Status())
	}
	data := rsp.Body()
	ret := &GetActivityDownLoadUrlRsp{}
	json.Unmarshal(data, ret)
	return ret.Data, nil
}

// 获取FIT文件
// url: 下载地址，oss地址 可从GetActivityDownLoadUrl获取
// fileName: 保存文件名
func (igps *Igps) GetFit(url, fileName string) error {
	if url == "" || fileName == "" {
		return errors.New("url or fileName is empty")
	}
	client := resty.New()
	rsp, err := client.R().Get(url)
	if err != nil {
		return err
	}
	if !rsp.IsSuccess() {
		return errors.New(rsp.Status())
	}
	path := igps.filepath
	if path == "" {
		path = "./"
	}
	filePath := path + fileName
	fWrite, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer fWrite.Close()
	fWrite.Write(rsp.Body())
	return err
}

// 完整下载fit文件。可按日期下载
// startData：起始日期可为空，格式：2020-01-01
// endData：结束日期可为空，格式：2020-01-01
func (igps *Igps) DownloadFitFiles(startData, endData string) error {
	if igps.token == "" {
		err := igps.Login()
		if err != nil {
			return err
		}
	}
	page := 1
	for {
		rsp, err := igps.GetActivityList(page, "", "")
		if err == nil {
			for _, row := range rsp.Data.Rows {
				url, err := igps.GetActivityDownLoadUrl(fmt.Sprintf("%v", row.RideId))
				if err == nil {
					name := row.StartTime + fmt.Sprintf("-%v", row.RideId) + ".fit"
					err := igps.GetFit(url, name)
					if err != nil {
						return err
					}
				} else {
					return err
				}
			}
			page++
			if page > rsp.Data.TotalPage {
				break
			}
		} else {
			return err
		}
	}
	return nil
}
