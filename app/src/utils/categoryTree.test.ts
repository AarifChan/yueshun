import type { ICategoryTreeNode } from '@/api/types/mall'
import { describe, expect, it } from 'vitest'
import { buildCategoryPanel, buildCategoryPickerOptions, collectCategoryIds, findCategoryNode, findCategoryRoot } from './categoryTree'

function node(partial: Partial<ICategoryTreeNode> & { id: number, name: string }): ICategoryTreeNode {
  return {
    parentId: 0,
    code: '',
    image: '',
    sort: 0,
    status: 1,
    productCount: 0,
    hasChildren: Boolean(partial.children?.length),
    children: [],
    ...partial,
  }
}

describe('buildCategoryPanel', () => {
  it('只有两级时用全部 + 二级网格，不编造三级', () => {
    const active = node({
      id: 1,
      name: '电缆电线类',
      children: [
        node({ id: 2, name: '电线', parentId: 1 }),
        node({ id: 3, name: '电缆', parentId: 1 }),
      ],
    })
    const panel = buildCategoryPanel(active)
    expect(panel.mode).toBe('grid')
    expect(panel.cards.map(c => c.name)).toEqual(['电线', '电缆'])
    expect(panel.sections).toEqual([])
  })

  it('有三级时按二级标题 + 三级网格分组，不把四级再展开成分组', () => {
    const active = node({
      id: 1071,
      name: '五金工具类',
      children: [
        node({
          id: 1072,
          name: '工具类',
          parentId: 1071,
          children: [
            node({
              id: 1248,
              name: '钳具',
              parentId: 1072,
              children: [node({ id: 1265, name: '钢丝钳', parentId: 1248 })],
            }),
            node({ id: 1121, name: '扳手', parentId: 1072 }),
          ],
        }),
      ],
    })
    const panel = buildCategoryPanel(active)
    expect(panel.mode).toBe('grouped')
    expect(panel.cards).toEqual([])
    expect(panel.sections).toHaveLength(1)
    expect(panel.sections[0].category.name).toBe('工具类')
    expect(panel.sections[0].children.map(c => c.name)).toEqual(['钳具', '扳手'])
    expect(panel.sections[0].children[0].children?.map(c => c.name)).toEqual(['钢丝钳'])
  })

  it('空分类返回空网格', () => {
    const panel = buildCategoryPanel(node({ id: 1, name: '空' }))
    expect(panel.mode).toBe('grid')
    expect(panel.cards).toEqual([])
  })
})

describe('findCategoryRoot / picker options', () => {
  const tree = [
    node({
      id: 1071,
      name: '五金工具类',
      children: [
        node({
          id: 1072,
          name: '工具类',
          parentId: 1071,
          children: [node({ id: 1248, name: '钳具', parentId: 1072 })],
        }),
      ],
    }),
    node({ id: 2000, name: '电缆电线类' }),
  ]

  it('能从三级节点找到一级根', () => {
    expect(findCategoryNode(tree, 1248)?.name).toBe('钳具')
    expect(findCategoryRoot(tree, 1248)?.name).toBe('五金工具类')
  })

  it('无当前分类时只列出一级', () => {
    expect(buildCategoryPickerOptions(tree, 0).map(o => o.name)).toEqual(['五金工具类', '电缆电线类'])
  })

  it('有当前分类时列出所属一级及其下级', () => {
    const options = buildCategoryPickerOptions(tree, 1248)
    expect(options[0]).toEqual({ id: 1071, name: '全部五金工具类商品', level: 1 })
    expect(options.map(o => o.name)).toEqual(['全部五金工具类商品', '工具类', '钳具'])
  })
})

describe('collectCategoryIds', () => {
  it('包含自身及全部下级，不含兄弟', () => {
    const tools = node({
      id: 1072,
      name: '工具类',
      children: [
        node({
          id: 1248,
          name: '钳具',
          parentId: 1072,
          children: [node({ id: 1265, name: '钢丝钳', parentId: 1248 })],
        }),
      ],
    })
    expect(collectCategoryIds(tools)).toEqual([1072, 1248, 1265])
    expect(collectCategoryIds()).toEqual([])
  })
})
