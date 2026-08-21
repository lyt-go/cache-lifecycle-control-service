# Bug 是什么

重试成功后旧回调覆盖终态并重复写入。

# 如何触发

让首轮失败，重试成功后再到达首轮延迟回调。

# 错误信息

late callback regressed state: Status=running Writes=2
