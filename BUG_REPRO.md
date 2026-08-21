# Bug 是什么

构建 panic 被恢复后，半初始化对象仍进入缓存。

# 如何触发

提交会在构建阶段失败的对象，再查询相同编号。

# 错误信息

partial object leaked into cache: CacheVisible=true Error=request rejected
