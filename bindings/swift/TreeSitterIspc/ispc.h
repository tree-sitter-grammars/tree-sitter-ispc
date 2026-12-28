#ifndef TREE_SITTER_ISPC_H_
#define TREE_SITTER_ISPC_H_

typedef struct TSLanguage TSLanguage;

#ifdef __cplusplus
extern "C" {
#endif

const TSLanguage *tree_sitter_ispc(void);

#ifdef __cplusplus
}
#endif

#endif // TREE_SITTER_ISPC_H_
