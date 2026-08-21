# Bug 是什么

第一批负载切片被第二批覆盖并丢失缓存可见状态。

# 如何触发

缓存 alpha 后提交 bravo，再读取第一批异步结果。

# 错误信息

first payload changed after second request: Payload=blpha CacheVisible=false
