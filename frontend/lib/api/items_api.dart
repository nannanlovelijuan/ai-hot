import 'dart:convert';
import 'package:dio/dio.dart';
import 'package:flutter/services.dart';
import 'package:ai_hot/models/item_model.dart';

/// 条目列表 API 抽象。
abstract class ItemsApi {
  Future<({List<ItemModel> items, String? nextCursor})> fetchItems({
    String? mode,
    String? category,
    String? sourceType,
    String? q,
    String? cursor,
    int take = 20,
  });
}

/// Dio 真实实现，调用 /api/public/items。
class RealItemsApi implements ItemsApi {
  final Dio _dio;

  RealItemsApi(this._dio);

  @override
  Future<({List<ItemModel> items, String? nextCursor})> fetchItems({
    String? mode,
    String? category,
    String? sourceType,
    String? q,
    String? cursor,
    int take = 20,
  }) async {
    final params = <String, dynamic>{'take': take};
    if (mode != null) params['mode'] = mode;
    if (category != null) params['category'] = category;
    if (sourceType != null) params['source_type'] = sourceType;
    if (q != null && q.isNotEmpty) params['q'] = q;
    if (cursor != null) params['cursor'] = cursor;

    final resp = await _dio.get<Map<String, dynamic>>(
      '/api/public/items',
      queryParameters: params,
    );
    final data = resp.data!;
    final itemList = (data['items'] as List<dynamic>)
        .map((e) => ItemModel.fromJson(e as Map<String, dynamic>))
        .toList();
    return (items: itemList, nextCursor: data['next_cursor'] as String?);
  }
}

/// Fixture 实现，从本地 JSON 文件读取，用于开发和测试。
/// 通过 --dart-define=USE_FIXTURES=true 启用。
class FixtureItemsApi implements ItemsApi {
  @override
  Future<({List<ItemModel> items, String? nextCursor})> fetchItems({
    String? mode,
    String? category,
    String? sourceType,
    String? q,
    String? cursor,
    int take = 20,
  }) async {
    final raw = await rootBundle.loadString('assets/fixtures/items.json');
    final data = json.decode(raw) as Map<String, dynamic>;
    final itemList = (data['items'] as List<dynamic>)
        .map((e) => ItemModel.fromJson(e as Map<String, dynamic>))
        .toList();
    return (items: itemList, nextCursor: data['next_cursor'] as String?);
  }
}
