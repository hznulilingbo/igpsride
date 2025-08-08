# igpsport fit文件下载

## 简单例子
--------------------
```
    igps := NewIgps(userName, password, token, filePath)
    err := igps.DownloadFitFiles("", "")
    if err != nil {
    	t.Log(err)
    }
```
### 用户名密码和token获取方式二选一
#### token获取可以查看网页F12 http头中authorization不带Bearer

### DownloadFitFiles起始和结束日期选填，空即为下载所有。日期格式为"2024-01-01"

## 所有接口都有注释说明