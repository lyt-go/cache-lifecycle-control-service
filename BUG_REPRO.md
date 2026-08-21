# Bug 是什么

池对象复用导致第二个请求继承前一个租户和负载。

# 如何触发

先完成 tenant-a/alpha 请求并归还对象，再提交 tenant-b/bravo 请求。

# 错误信息

second request inherited pooled data: Tenant=tenant-a Payload=alpha
