# Bug 是什么

发布失败前已记录成功事件，且提交和审计状态重复。

# 如何触发

先提交缓存写入，再让事件发布返回临时失败。

# 错误信息

commit boundary was lost: Writes=4 Events=1 AuditStatus=published Tenant empty
