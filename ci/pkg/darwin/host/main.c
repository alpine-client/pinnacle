// Runs the JVM inside Alpine Client.app so macOS attributes the launcher to the bundle, not to "java".
// Usage: alpine-client-launcher <path/to/libjli.dylib> [java arguments...]
#include <dlfcn.h>
#include <stdio.h>

typedef int (*jli_launch_fn)(int argc, char **argv, int jargc, const char **jargv, int appclassc,
                             const char **appclassv, const char *fullversion, const char *dotversion,
                             const char *pname, const char *lname, unsigned char javaargs,
                             unsigned char cpwildcard, unsigned char javaw, int ergo);

static jli_launch_fn jli_launch;

static int launch(int argc, char **argv) {
    return jli_launch(argc, argv, 0, NULL, 0, NULL, "", "", "java", "java", 0, 0, 0, 0);
}

int main(int argc, char **argv) {
    // On macOS JLI_Launch calls main again on a new thread, passing the arguments it was given.
    if (jli_launch != NULL) {
        return launch(argc, argv);
    }

    if (argc < 2) {
        fprintf(stderr, "usage: %s <libjli.dylib> [java arguments...]\n", argv[0]);
        return 2;
    }

    void *jli = dlopen(argv[1], RTLD_NOW | RTLD_LOCAL);
    if (jli == NULL) {
        fprintf(stderr, "alpine-client-launcher: %s\n", dlerror());
        return 1;
    }

    jli_launch = (jli_launch_fn)dlsym(jli, "JLI_Launch");
    if (jli_launch == NULL) {
        fprintf(stderr, "alpine-client-launcher: %s\n", dlerror());
        return 1;
    }

    argv[1] = "java";
    return launch(argc - 1, argv + 1);
}
