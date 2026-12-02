import type { ICategoryTreeNode } from '@/api/types/mall'

export type CategoryPanelMode = 'grouped' | 'grid'

export interface CategoryPanelSection {
  category: ICategoryTreeNode
  children: ICategoryTreeNode[]
}

export interface CategoryPanel {
  mode: CategoryPanelMode
  /** 三级结构：二级分组标题 + 三级卡片 */
  sections: CategoryPanelSection[]
  /** 只有两级时：直接展示子分类卡片网格 */
  cards: ICategoryTreeNode[]
}

export interface CategoryPickerOption {
  id: number
  name: string
  level: number
}

/** 在分类树中查找节点 */
export function findCategoryNode(nodes: ICategoryTreeNode[] | undefined, id: number): ICategoryTreeNode | undefined {
  if (!id || !nodes?.length) {
    return undefined
  }
  for (const node of nodes) {
    if (node.id === id) {
      return node
    }
    const found = findCategoryNode(node.children, id)
    if (found) {
      return found
    }
  }
  return undefined
}

/** 查找包含该分类的一级分类 */
export function findCategoryRoot(nodes: ICategoryTreeNode[] | undefined, id: number): ICategoryTreeNode | undefined {
  if (!id || !nodes?.length) {
    return undefined
  }
  for (const root of nodes) {
    if (root.id === id || findCategoryNode(root.children, id)) {
      return root
    }
  }
  return undefined
}

/**
 * 按真实树深度生成右侧面板数据：
 * - 任一子分类还有下级：按「二级标题 + 三级网格」分组（更深层级不在分类页展开）
 * - 只有两级：全部入口 + 二级卡片网格
 */
export function buildCategoryPanel(active?: ICategoryTreeNode | null): CategoryPanel {
  const children = active?.children ?? []
  const hasGrandchildren = children.some(child => (child.children?.length ?? 0) > 0)
  if (hasGrandchildren) {
    return {
      mode: 'grouped',
      sections: children.map(child => ({
        category: child,
        children: child.children ?? [],
      })),
      cards: [],
    }
  }
  return {
    mode: 'grid',
    sections: [],
    cards: children,
  }
}

/** 商品列表「分类」下拉选项：无当前分类时列出一级；有则列出所属一级及其下级 */
export function buildCategoryPickerOptions(tree: ICategoryTreeNode[], currentId: number): CategoryPickerOption[] {
  if (!currentId) {
    return (tree ?? []).map(node => ({ id: node.id, name: node.name, level: 1 }))
  }
  const root = findCategoryRoot(tree, currentId)
  if (!root) {
    return (tree ?? []).map(node => ({ id: node.id, name: node.name, level: 1 }))
  }
  const options: CategoryPickerOption[] = [
    { id: root.id, name: `全部${root.name}商品`, level: 1 },
  ]
  const walk = (nodes: ICategoryTreeNode[] | undefined, level: number) => {
    for (const node of nodes ?? []) {
      options.push({ id: node.id, name: node.name, level })
      if (node.children?.length) {
        walk(node.children, level + 1)
      }
    }
  }
  walk(root.children, 2)
  return options
}

/** 收集某分类及其全部下级 id，用于商品列表筛选 */
export function collectCategoryIds(node?: ICategoryTreeNode | null): number[] {
  if (!node) {
    return []
  }
  const ids = [node.id]
  for (const child of node.children ?? []) {
    ids.push(...collectCategoryIds(child))
  }
  return ids
}
