//go:build darwin

#import <Foundation/Foundation.h>
#import <ServiceManagement/ServiceManagement.h>
#include "login_darwin.h"

int netdots_set_launch_at_login(int enabled) {
	@autoreleasepool {
		if (@available(macOS 13.0, *)) {
			SMAppService *service = SMAppService.mainAppService;
			NSError *error = nil;
			SMAppServiceStatus status = service.status;
			if (enabled) {
				if (status == SMAppServiceStatusEnabled || status == SMAppServiceStatusRequiresApproval) {
					return 0;
				}
				if (![service registerAndReturnError:&error]) {
					return 1;
				}
				return 0;
			}
			if (status == SMAppServiceStatusNotRegistered || status == SMAppServiceStatusNotFound) {
				return 0;
			}
			if (![service unregisterAndReturnError:&error]) {
				return 1;
			}
			return 0;
		}
		return 2;
	}
}
