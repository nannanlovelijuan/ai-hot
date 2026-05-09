import 'dart:convert';
import 'package:dio/dio.dart';
import 'package:flutter/services.dart';
import 'package:ai_hot/models/daily_model.dart';

/// 日报 API 抽象。
abstract class DailyApi {
  Future<DailyReport?> fetchLatest();
  Future<DailyReport?> fetchByDate(String date);
  Future<List<DailySummary>> fetchHistory({int take = 365});
}

/// Dio 真实实现。
class RealDailyApi implements DailyApi {
  final Dio _dio;

  RealDailyApi(this._dio);

  @override
  Future<DailyReport?> fetchLatest() async {
    try {
      final resp = await _dio.get<Map<String, dynamic>>('/api/public/daily');
      return DailyReport.fromJson(resp.data!);
    } on DioException catch (e) {
      if (e.response?.statusCode == 404) return null;
      rethrow;
    }
  }

  @override
  Future<DailyReport?> fetchByDate(String date) async {
    try {
      final resp = await _dio.get<Map<String, dynamic>>('/api/public/daily/$date');
      return DailyReport.fromJson(resp.data!);
    } on DioException catch (e) {
      if (e.response?.statusCode == 404) return null;
      rethrow;
    }
  }

  @override
  Future<List<DailySummary>> fetchHistory({int take = 365}) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/api/public/dailies',
      queryParameters: {'take': take},
    );
    return (resp.data!['dailies'] as List<dynamic>)
        .map((e) => DailySummary.fromJson(e as Map<String, dynamic>))
        .toList();
  }
}

/// Fixture 实现，从本地 JSON 读取。
class FixtureDailyApi implements DailyApi {
  Map<String, dynamic>? _cache;

  Future<Map<String, dynamic>> _load() async {
    _cache ??= json.decode(await rootBundle.loadString('assets/fixtures/daily.json')) as Map<String, dynamic>;
    return _cache!;
  }

  @override
  Future<DailyReport?> fetchLatest() async {
    final data = await _load();
    final latest = data['latest'] as Map<String, dynamic>?;
    return latest != null ? DailyReport.fromJson(latest) : null;
  }

  @override
  Future<DailyReport?> fetchByDate(String date) async {
    final data = await _load();
    final history = data['history'] as List<dynamic>? ?? [];
    final match = history.cast<Map<String, dynamic>>().where((h) => h['date'] == date).firstOrNull;
    return match != null ? DailyReport.fromJson(match) : null;
  }

  @override
  Future<List<DailySummary>> fetchHistory({int take = 365}) async {
    final data = await _load();
    final history = (data['history'] as List<dynamic>? ?? []).cast<Map<String, dynamic>>();
    return history.take(take).map(DailySummary.fromJson).toList();
  }
}
