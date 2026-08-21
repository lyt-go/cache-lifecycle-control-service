# Bug 是什么

失败事务没有回滚写入，审计和资源状态也未收敛。

# 如何触发

开启资源事务完成写入后，让后续业务步骤返回失败。

# 错误信息

failed transaction left writes: Status=committed Writes=1 AuditStatus=committed Released=false
