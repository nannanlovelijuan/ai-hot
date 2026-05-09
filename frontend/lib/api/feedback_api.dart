import 'package:dio/dio.dart';

/// 反馈提交 API 抽象。
abstract class FeedbackApi {
  Future<void> submit({required String content, String? contact});
}

/// 真实 Dio 实现，POST /api/feedback，超时 10 秒。
class RealFeedbackApi implements FeedbackApi {
  final Dio _dio;

  RealFeedbackApi(this._dio);

  @override
  Future<void> submit({required String content, String? contact}) async {
    await _dio.post(
      '/api/feedback',
      data: {'content': content, if (contact != null && contact.isNotEmpty) 'contact': contact},
      options: Options(receiveTimeout: const Duration(seconds: 10), sendTimeout: const Duration(seconds: 10)),
    );
  }
}
