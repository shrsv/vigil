//go:build android

#include <jni.h>
#include <stdlib.h>
#include <string.h>

static JavaVM *vm;
static jclass bridge;
static jmethodID call_method;

void vigil_setup(JNIEnv *env, jclass cls) {
	(*env)->GetJavaVM(env, &vm);
	bridge = (*env)->NewGlobalRef(env, cls);
	call_method = (*env)->GetStaticMethodID(env, cls, "call", "([B[B)[B");
}

// The result is the caller's to free.
char *vigil_string(JNIEnv *env, jbyteArray bytes) {
	jsize n = bytes ? (*env)->GetArrayLength(env, bytes) : 0;
	char *out = calloc((size_t)n + 1, 1);
	if (n > 0) {
		(*env)->GetByteArrayRegion(env, bytes, 0, n, (jbyte *)out);
	}
	return out;
}

jbyteArray vigil_bytes(JNIEnv *env, const char *s) {
	jsize n = (jsize)strlen(s);
	jbyteArray out = (*env)->NewByteArray(env, n);
	if (out) {
		(*env)->SetByteArrayRegion(env, out, 0, n, (const jbyte *)s);
	}
	return out;
}

char *vigil_call(const char *name, const char *payload) {
	JNIEnv *env = NULL;
	int attached = 0;
	if (!vm) {
		return strdup("");
	}
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) {
			return strdup("");
		}
		attached = 1;
	}
	jbyteArray jname = vigil_bytes(env, name);
	jbyteArray jpayload = vigil_bytes(env, payload);
	jbyteArray result = (*env)->CallStaticObjectMethod(env, bridge, call_method, jname, jpayload);
	char *out;
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionDescribe(env);
		(*env)->ExceptionClear(env);
		out = strdup("");
	} else {
		out = vigil_string(env, result);
		(*env)->DeleteLocalRef(env, result);
	}
	(*env)->DeleteLocalRef(env, jname);
	(*env)->DeleteLocalRef(env, jpayload);
	if (attached) {
		(*vm)->DetachCurrentThread(vm);
	}
	return out;
}
