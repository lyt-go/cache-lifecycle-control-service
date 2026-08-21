# Bug 是什么

关闭校验时 typed-nil 仍触发校验并拒绝正常请求。

# 如何触发

关闭可选校验，提交带 tenant-a 的缓存请求。

# 错误信息

default validation failed: Status=rejected Error=request rejected
