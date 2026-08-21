# Bug 是什么

请求取消后后台调度仍扩散重试，关停无法结束。

# 如何触发

取消排队请求，随后触发服务关停。

# 错误信息

background retries continued: BackgroundCalls=5 Status=draining CacheVisible=false
