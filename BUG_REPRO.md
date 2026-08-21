# Bug 是什么

相邻请求的取消生命周期互相污染。

# 如何触发

取消第一个请求后立刻发送一个正常请求。

# 错误信息

cancelled request continued: Attempts=2 Error=nil
