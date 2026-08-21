# Bug 是什么

临时失败重试路径重复提交缓存写入。

# 如何触发

让下游首次返回临时失败，第二次调用恢复成功。

# 错误信息

duplicate or missing commit: Attempts=2 Writes=4 AuditStatus=committed
